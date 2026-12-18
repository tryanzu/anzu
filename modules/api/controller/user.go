package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/tryanzu/core/board/search"
	"github.com/tryanzu/core/core/config"
	"github.com/tryanzu/core/core/user"
	"github.com/tryanzu/core/deps"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Users paginated fetch. Served only behind users:admin, so each item is an
// AdminUser: the public view plus the email, never the hash or the code.
func Users(c *gin.Context) {
	var (
		limit  = 10
		sort   = c.Query("sort")
		before *primitive.ObjectID
		after  *primitive.ObjectID
	)
	if n, err := strconv.Atoi(c.Query("limit")); err == nil && n <= 50 {
		limit = n
	}

	if bid := c.Query("before"); len(bid) > 0 {
		if _, err := primitive.ObjectIDFromHex(bid); err == nil {
			id, _ := primitive.ObjectIDFromHex(bid)
			before = &id
		}
	}

	if bid := c.Query("after"); len(bid) > 0 {
		if _, err := primitive.ObjectIDFromHex(bid); err == nil {
			id, _ := primitive.ObjectIDFromHex(bid)
			after = &id
		}
	}

	set, err := user.FetchBy(
		deps.Container,
		user.Page(limit, sort == "reverse", before, after),
	)
	if err != nil {
		panic(err)
	}
	list := make([]user.AdminUser, 0, len(set.List))
	for _, usr := range set.List {
		list = append(list, usr.Admin())
	}
	c.JSON(200, gin.H{"list": list, "count": set.Count})
}

func SearchUsers(c *gin.Context) {
	match := c.Param("name")
	if len(match) > 20 || len(match) == 0 {
		jsonErr(c, http.StatusBadRequest, "invalid match string")
		return
	}
	results := search.Users(match)
	c.JSON(200, gin.H{"list": results})
}

type upsertBanForm struct {
	RelatedTo string              `json:"related_to" binding:"required,eq=site|eq=post|eq=comment"`
	RelatedID *primitive.ObjectID `json:"related_id"`
	UserID    primitive.ObjectID  `json:"user_id"`
	Reason    string              `json:"reason" binding:"required"`
	Content   string              `json:"content" binding:"max=255"`
}

// Ban endpoint.
func Ban(c *gin.Context) {
	var form upsertBanForm
	if err := c.BindJSON(&form); err != nil {
		jsonBindErr(c, http.StatusBadRequest, "Invalid ban request, check parameters", err)
		return
	}
	rules := config.C.Rules()
	if _, exists := rules.BanReasons[form.Reason]; !exists {
		jsonErr(c, http.StatusBadRequest, "Invalid ban category")
		return
	}
	ban, err := user.UpsertBan(deps.Container, user.Ban{
		UserID:    form.UserID,
		RelatedID: form.RelatedID,
		RelatedTo: form.RelatedTo,
		Content:   form.Content,
		Reason:    form.Reason,
	})
	if err != nil {
		panic(err)
	}

	//events.In <- events.NewFlag(flag.ID)
	c.JSON(200, gin.H{"status": "okay", "ban": ban})
}

// BanReasons endpoint.
func BanReasons(c *gin.Context) {
	rules := config.C.Rules()
	reasons := []string{}
	for k := range rules.BanReasons {
		reasons = append(reasons, k)
	}
	c.JSON(200, gin.H{"status": "okay", "reasons": reasons})
}

// RecoveryLink handler. Validates and performs proper flow forwards.
func RecoveryLink(c *gin.Context) {
	var (
		token = c.Param("token")
	)
	if len(token) == 0 {
		c.Redirect(http.StatusTemporaryRedirect, "/")
		return
	}
	usr, auth, err := user.UseRecoveryToken(deps.Container, c.ClientIP(), token)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/")
		return
	}
	bucket := sessions.Default(c)
	bucket.Set("jwt", auth)
	_ = bucket.Save()
	c.Redirect(http.StatusTemporaryRedirect, "/u/"+usr.UserNameSlug+"/"+usr.Id.Hex())
}
