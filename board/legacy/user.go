package handle

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/golang-jwt/jwt/v4"
	"github.com/kennygrant/sanitize"
	"github.com/nfnt/resize"
	"github.com/tryanzu/core/board/comments"
	"github.com/tryanzu/core/board/legacy/model"
	"github.com/tryanzu/core/core/config"
	"github.com/tryanzu/core/core/events"
	u "github.com/tryanzu/core/core/user"
	"github.com/tryanzu/core/deps"
	"github.com/tryanzu/core/modules/acl"
	"github.com/tryanzu/core/modules/content"
	"github.com/tryanzu/core/modules/exceptions"
	"github.com/tryanzu/core/modules/gaming"
	"github.com/tryanzu/core/modules/helpers"
	"github.com/tryanzu/core/modules/security"
	"github.com/tryanzu/core/modules/user"
	"github.com/xuyu/goredis"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"image"
	// Image package needs to know how to interpret gif, png, jpeg files
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"
)

type UserAPI struct {
	Errors       *exceptions.ExceptionsModule `inject:""`
	CacheService *goredis.Redis               `inject:""`
	User         *user.Module                 `inject:""`
	Content      *content.Module              `inject:""`
	Gaming       *gaming.Module               `inject:""`
	Acl          *acl.Module                  `inject:""`
	Security     *security.Module             `inject:""`
}

func (di *UserAPI) UserCategorySubscribe(c *gin.Context) {

	var user model.User

	// Get the database interface from the DI
	database := deps.Container.Mgo()
	redis := di.CacheService
	user_id := c.MustGet("user_id")
	category_id := c.Param("id")
	user_bson_id, _ := primitive.ObjectIDFromHex(user_id.(string))

	if !func() bool { _, err := primitive.ObjectIDFromHex(category_id) ; return err == nil }() {

		c.JSON(400, gin.H{"status": "error", "message": "Invalid category id."})
		return
	}

	categoryIDHex, _ := primitive.ObjectIDFromHex(category_id)
	count, err := database.Collection("categories").CountDocuments(context.Background(), bson.M{"_id": categoryIDHex, "parent": bson.M{"$exists": true}})
	if err != nil || count == 0 {
		c.JSON(400, gin.H{"status": "error", "message": "No such category."})
		return
	}

	// Get the user using the session
	err = database.Collection("users").FindOne(context.Background(), bson.M{"_id": user_bson_id}).Decode(&user)

	if err != nil {
		panic(err)
	}

	for _, user_category_id := range user.Categories {

		if user_category_id.Hex() == category_id {

			c.JSON(200, gin.H{"status": "okay", "message": "already-following"})
			return
		}
	}

	_, err = database.Collection("users").UpdateOne(context.Background(), bson.M{"_id": user.Id}, bson.M{"$push": bson.M{"categories": categoryIDHex}})

	if err != nil {
		panic(err)
	}

	// Create the set inside redis and move on
	_, _ = redis.SAdd("user:categories:"+user_id.(string), category_id)

	c.JSON(200, gin.H{"status": "okay"})
}

func (di *UserAPI) UserCategoryUnsubscribe(c *gin.Context) {

	// Get the database interface from the DI
	database := deps.Container.Mgo()
	redis := di.CacheService
	user_id := c.MustGet("user_id")
	category_id := c.Param("id")
	user_bson_id, _ := primitive.ObjectIDFromHex(user_id.(string))

	if !func() bool { _, err := primitive.ObjectIDFromHex(category_id) ; return err == nil }() {

		c.JSON(400, gin.H{"status": "error", "message": "Invalid category id."})
		return
	}

	categoryIDHex, _ := primitive.ObjectIDFromHex(category_id)
	count, err := database.Collection("categories").CountDocuments(context.Background(), bson.M{"_id": categoryIDHex, "parent": bson.M{"$exists": true}})
	if err != nil || count == 0 {
		c.JSON(400, gin.H{"status": "error", "message": "No such category."})
		return
	}

	remove := []primitive.ObjectID{categoryIDHex}
	_, err = database.Collection("users").UpdateOne(context.Background(), bson.M{"_id": user_bson_id}, bson.M{"$pullAll": bson.M{"categories": remove}})

	if err != nil {
		panic(err)
	}

	// Create the set inside redis and move on
	_, _ = redis.SRem("user:categories:"+user_id.(string), category_id)

	c.JSON(200, gin.H{"status": "okay"})
}

func (di *UserAPI) UserGetOne(c *gin.Context) {
	user_id := c.Param("id")
	if !func() bool { _, err := primitive.ObjectIDFromHex(user_id) ; return err == nil }() {
		c.JSON(400, gin.H{"status": "error", "message": "Invalid user id."})
		return
	}

	// Get the user using its id
	id, _ := primitive.ObjectIDFromHex(user_id)
	usr, err := di.User.Get(id)
	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": err.Error()})
		return
	}

	// Save the activity
	if uid, auth := c.Get("user_id"); auth {
		userID, _ := primitive.ObjectIDFromHex(uid.(string))
		events.In <- events.TrackActivity(model.Activity{
			UserId:    userID,
			Event:     "user",
			RelatedId: usr.Data().Id,
		})
	}

	// Other people see only the public view. The email is added only when
	// the verified requester is the user being viewed.
	data := usr.Data()
	if requester, ok := c.Get("userID"); ok {
		if rid, ok := requester.(primitive.ObjectID); ok && !rid.IsZero() && rid == data.Id {
			c.JSON(200, u.AdminUser{PublicUser: data.Public(), Email: data.Email})
			return
		}
	}
	c.JSON(200, data.Public())
}

func (di *UserAPI) UserGetByToken(c *gin.Context) {
	id := c.MustGet("user_id")
	if !func() bool { _, err := primitive.ObjectIDFromHex(id.(string)) ; return err == nil }() {
		c.JSON(400, gin.H{"status": "error", "message": "Invalid request, need valid token."})
		return
	}

	// Get the user using its id
	uid, _ := primitive.ObjectIDFromHex(id.(string))
	usr, err := di.User.Get(uid)
	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": err.Error()})
		return
	}

	go func(usr *user.One) {

		// Track user sign in
		usr.TrackUserSignin(c.ClientIP())

		// Does daily login calculations
		g := di.Gaming.Get(usr)
		g.DailyLogin()
	}(usr)

	session_id := c.MustGet("session_id").(string)

	self := usr.Data().Self()
	self.SessionID = session_id

	if len(self.Categories) == 0 {
		self.Categories = make([]primitive.ObjectID, 0)
	}

	// Alright, go back and send the user's own view, without secrets
	c.JSON(200, self)
}

func (di UserAPI) UserGetJwtToken(c *gin.Context) {
	qs := c.Request.URL.Query()

	// Get the email or the username or the id and its password
	email, password := qs.Get("email"), qs.Get("password")
	usr, err := di.User.Get(bson.M{
		"email":      email,
		"deleted_at": bson.M{"$exists": false},
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Couldn't find an account with those credentials."})
		return
	}

	// Development mode
	if env := deps.ENV; env != "dev" {
		hash := helpers.Sha256(password)
		if usr.Data().Password != hash && !helpers.CheckPasswordHash(password, usr.Data().Password) {
			c.JSON(400, gin.H{"status": "error", "message": "Account credentials are not correct.", "code": 400})
			return
		}
	}
	sessionID := c.MustGet("session_id").(string)
	remember := 72
	if n, err := strconv.Atoi(qs.Get("remember")); err == nil {
		remember = n
	}

	// Generate JWT with the information about the user
	token := di.generateUserToken(c, usr.Data().Id, usr.Data().Roles, remember)

	// Authenticate requesting permissions
	permission := c.Query("permission")
	if permission != "" {
		perms := di.Acl.User(usr.Data().Id)

		if !perms.Can(permission) {
			c.AbortWithStatus(401)
			return
		}
	}
	c.JSON(200, gin.H{"status": "okay", "token": token, "session_id": sessionID, "expires": remember})
}

func (di *UserAPI) UserUpdateProfileAvatar(c *gin.Context) {

	// Check for user token
	userID := c.MustGet("user_id")
	uid, _ := primitive.ObjectIDFromHex(userID.(string))

	// Check the file inside the request
	file, header, err := c.Request.FormFile("file")

	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": "Could not get the file..."})
		return
	}

	defer file.Close()

	var extension, name string
	extension = filepath.Ext(header.Filename)
	name = primitive.NewObjectID().Hex()
	if extension == "" {
		extension = ".jpg"
	}

	img, _, err := image.Decode(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Could not read an image file..."})
		return
	}
	m := resize.Resize(120, 0, img, resize.Lanczos3)
	buff := new(bytes.Buffer)
	// encode image to buffer
	err = png.Encode(buff, m)
	if err != nil {
		fmt.Println("failed to create buffer", err)
	}
	// convert buffer to reader
	reader := bytes.NewReader(buff.Bytes())
	path := "users/" + name + extension
	err = deps.Container.S3().PutReader(path, reader, reader.Size(), "image/png")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err})
		return
	}

	url := "https://s3-us-west-1.amazonaws.com/spartan-board/" + path

	// Update the user image as well
	_, _ = deps.Container.Mgo().Collection("users").UpdateOne(context.Background(), bson.M{"_id": uid}, bson.M{"$set": bson.M{"image": url}})

	c.JSON(200, gin.H{"status": "okay", "url": url})
}

func (di *UserAPI) UserUpdateProfile(c *gin.Context) {
	var (
		user model.User
		form map[string]string
	)
	uid := c.MustGet("userID").(primitive.ObjectID)
	err := deps.Container.Mgo().Collection("users").FindOne(context.Background(), bson.M{"_id": uid}).Decode(&user)
	if err != nil {
		panic(err)
	}

	if c.BindWith(&form, binding.JSON) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid auth request."})
		return
	}

	set := bson.M{}
	if username, exists := form["username"]; exists {
		if user.NameChanges > 3 {
			c.JSON(400, gin.H{"status": "error", "message": "Cannot change username more than 4 times."})
			return
		}
		validator := regexp.MustCompile(`^[a-zA-Z]+([_.-]?[a-zA-Z0-9])*$`)

		if !validator.MatchString(username) || strings.Count(username, "") < 3 || strings.Count(username, "") > 21 {
			c.JSON(400, gin.H{"status": "error", "message": "Invalid username. Must have only alphanumeric characters."})
			return
		}

		usernameSlug := sanitize.Path(sanitize.Accents(username))

		// Check whether user exists
		count, _ := deps.Container.Mgo().Collection("users").CountDocuments(context.Background(), bson.M{"username_slug": usernameSlug})
		if count == 0 {
			set["username"] = username
			set["username_slug"] = usernameSlug
			set["name_changes"] = user.NameChanges + 1
		}
	}

	if description, exists := form["description"]; exists {
		if len([]rune(description)) > 60 {
			description = helpers.Truncate(description, 57) + "..."
		}

		set["description"] = description
	}

	if email, exists := form["email"]; exists && user.Email != email {
		if !helpers.IsEmail(email) {
			c.JSON(400, gin.H{"status": "error", "message": "Invalid email address.", "details": "invalid-email", "fields": []string{"email"}})
			return
		}

		_, err := di.User.Get(bson.M{"$or": []bson.M{
			{"email": email},
			{"facebook.email": email},
		}})

		if err == nil {
			c.JSON(400, gin.H{"status": "error", "message": "Email already in use.", "details": "repeated-email", "fields": []string{"email"}})
			return
		}

		set["email"] = email
		set["ver_code"] = helpers.StrRandom(12)
		set["validated"] = false
	}

	if phone, exists := form["phone"]; exists && len([]rune(phone)) < 32 {
		set["phone"] = phone
	}

	if bt, exists := form["battlenet_id"]; exists && len([]rune(bt)) < 32 {
		set["battlenet_id"] = bt
	}

	if steam, exists := form["steam_id"]; exists && len([]rune(steam)) < 32 {
		set["steam_id"] = steam
	}

	if origin, exists := form["origin_id"]; exists && len([]rune(origin)) < 32 {
		set["origin_id"] = origin
	}

	if country, exists := form["country"]; exists && len([]rune(country)) <= 3 {
		set["country"] = country
	}

	if v, exists := form["emailNotifications"]; exists {
		if v == "true" {
			set["emailNotifications"] = true
		} else if v == "false" {
			set["emailNotifications"] = false
		}
	}

	if password, exists := form["password"]; exists {
		if len([]rune(password)) < 4 {
			c.JSON(400, gin.H{"status": "error", "message": "Invalid password, too short."})
			return
		}

		if hashed, err := helpers.HashPassword(password); err == nil {
			set["password"] = hashed
		}
	}

	set["updated_at"] = time.Now()

	// Update the user profile with some godness
	_, err = deps.Container.Mgo().Collection("users").UpdateOne(context.Background(), bson.M{"_id": user.Id}, bson.M{"$set": set})
	if err != nil {
		panic(err)
	}
	usr, err := u.FindId(deps.Container, user.Id)
	if err != nil {
		panic(err)
	}
	if _, emailChanged := set["email"]; emailChanged {
		_ = usr.ConfirmationEmail(deps.Container)
	}

	c.JSON(200, gin.H{"status": "okay", "user": usr.Self()})
}

func (di *UserAPI) UserValidateEmail(c *gin.Context) {
	code := c.Param("code")
	if len(code) == 0 {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	// Attempt to get the user by the confirmation code
	usr, err := di.User.Get(bson.M{"ver_code": code, "validated": false})
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/")
		return
	}

	usr.MarkAsValidated()
	c.Redirect(http.StatusTemporaryRedirect, "/")
}

func (di *UserAPI) UserRegisterAction(c *gin.Context) {
	var form model.UserRegisterForm
	if c.BindJSON(&form) != nil {
		c.JSON(400, gin.H{"status": "error", "message": "Missing information to process the request", "code": 400})
		return
	}

	usr, err := di.User.SignUp(form.Email, form.UserName, form.Password, form.Referral)
	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": err.Error()})
		return
	}

	// Confirmation email.
	user, err := u.FindId(deps.Container, usr.Data().Id)
	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": err.Error()})
		return
	}

	err = user.ConfirmationEmail(deps.Container)
	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": err.Error()})
		return
	}

	// Generate token if auth is going to perform
	token := di.generateUserToken(c, usr.Data().Id, usr.Data().Roles, 72)

	// Finished creating the post
	c.JSON(200, gin.H{"status": "okay", "code": 200, "token": token})
}

func (di *UserAPI) UserGetActivity(c *gin.Context) {
	var (
		limit    = 10
		offset   = 0
		activity = []model.UserActivity{}
		kind     = c.Param("kind")
		user_id  = c.Param("id")
		database = deps.Container.Mgo()
	)

	// Get the database interface from the DI
	if !func() bool { _, err := primitive.ObjectIDFromHex(user_id) ; return err == nil }() {
		c.JSON(400, gin.H{"status": "error", "message": "Invalid user id."})
		return
	}

	userID, _ := primitive.ObjectIDFromHex(user_id)
	usr, err := di.User.Get(userID)
	if err != nil {
		c.JSON(400, gin.H{"status": "error", "message": err.Error()})
		return
	}

	if n, err := strconv.Atoi(c.Query("limit")); err == nil && n <= 50 {
		limit = n
	}

	if n, err := strconv.Atoi(c.Query("offset")); err == nil {
		offset = n
	}

	switch kind {
	case "comments":
		type Post struct {
			ID    primitive.ObjectID `bson:"_id"`
			Title string             `bson:"title"`
			Slug  string             `bson:"slug"`
		}

		comments, err := comments.FetchBy(deps.Container, comments.User(usr.Data().Id, limit, offset))
		if err != nil {
			panic(err)
		}

		var (
			postIds []primitive.ObjectID
			posts   []Post
			pmap    map[primitive.ObjectID]Post
		)

		for _, c := range comments.List {
			if c.ReplyType == "post" {
				postIds = append(postIds, c.ReplyTo)
			} else {
				if !c.PostId.IsZero() {
					postIds = append(postIds, c.PostId)
				}
			}
		}

		if len(postIds) > 0 {
			cursor, err := database.Collection("posts").Find(context.Background(), bson.M{"_id": bson.M{"$in": postIds}}, nil)
			if err != nil {
				panic(err)
			}
			defer cursor.Close(context.Background())
			err = cursor.All(context.Background(), &posts)
			if err != nil {
				panic(err)
			}
			pmap = make(map[primitive.ObjectID]Post, len(posts))
			for _, p := range posts {
				pmap[p.ID] = p
			}
		}

		count, err := database.Collection("comments").CountDocuments(context.Background(), bson.M{"user_id": usr.Data().Id, "deleted_at": bson.M{"$exists": false}})
		if err != nil {
			panic(err)
		}

		for _, c := range comments.List {
			post, exists := pmap[c.PostId]
			if !exists {
				continue
			}
			activity = append(activity, model.UserActivity{
				Id:        post.ID,
				Title:     post.Title,
				Slug:      post.Slug,
				Content:   c.Content,
				Created:   c.Created,
				Directive: "commented",
				Author: map[string]string{
					"id":   usr.Data().Id.Hex(),
					"name": usr.Data().UserName,
				},
			})
		}

		// Sort the full set of posts by the time they happened
		sort.Sort(model.ByCreatedAt(activity))

		c.JSON(200, gin.H{"count": count, "activity": activity})

	default:

		c.JSON(400, gin.H{"status": "error", "message": "Invalid request."})
	}
}

func (di *UserAPI) UserAutocompleteGet(c *gin.Context) {

	// Get the database interface from the DI
	database := deps.Container.Mgo()

	var users []gin.H

	qs := c.Request.URL.Query()
	name := qs.Get("search")
	if name != "" {
		cursor, err := database.Collection("users").Find(context.Background(), bson.M{"username": bson.M{"$regex": "^" + name, "$options": "i"}}, nil)
		if err == nil {
			defer cursor.Close(context.Background())
			err = cursor.All(context.Background(), &users)
		}
		if err != nil {
			panic(err)
		}

		c.JSON(200, gin.H{"users": users})
	}
}

type userToken struct {
	Address string   `json:"address"`
	UserID  string   `json:"user_id"`
	Scopes  []string `json:"scope"`
	jwt.RegisteredClaims
}

func (di *UserAPI) generateUserToken(c *gin.Context, id primitive.ObjectID, roles []user.UserRole, expiration int) string {
	scope := make([]string, len(roles))
	for k, role := range roles {
		scope[k] = role.Name
	}
	if expiration <= 0 {
		expiration = 24
	}
	claims := userToken{
		c.ClientIP(),
		id.Hex(),
		scope,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(expiration))),
			Issuer:    "anzu",
		},
	}

	conf := config.C.Copy()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Use the secret inside the configuration to encrypt it
	tkn, err := token.SignedString([]byte(conf.Security.Secret))
	if err != nil {
		panic(err)
	}

	return tkn
}
