package realtime

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"html"
	"strings"
	"sync"
	"time"

	"github.com/desertbit/glue"
	"github.com/golang-jwt/jwt/v4"
	"github.com/tryanzu/core/board/flags"
	"github.com/tryanzu/core/core/content"
	"github.com/tryanzu/core/core/events"
	"github.com/tryanzu/core/core/user"
	"github.com/tryanzu/core/deps"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Client contains a message to be broadcasted to a channel
type Client struct {
	Raw      *glue.Socket
	Channels *sync.Map
	// Channels map[string]*glue.Channel
	User *user.User
	Read chan SocketEvent

	seqHits  int
	lastRead *time.Time
}

func (c *Client) readWorker() {
	ledis := deps.Container.LedisDB()
	now := time.Now()
	c.seqHits = 0
	c.lastRead = &now
	for e := range c.Read {
		if c == nil || c.User != nil && user.IsBanned(deps.Container, c.User.Id) {
			continue
		}
		switch e.Event {
		case "auth":
			c.readAuth(e)
		case "auth:clean":
			c.readAuthClean(e)
		case "listen":
			c.readListen(e)
		case "unlisten":
			channel, exists := e.Params["chan"].(string)
			if !exists {
				log.Debugf("Could not remove channel: missing id")
				continue
			}
			c.Channels.Delete(channel)
			c.SafeWrite(SocketEvent{
				Event: "unlisten:ready",
				Params: map[string]interface{}{
					"chan": channel,
				},
			}.encode())
			counters <- c
		case "chat:message":
			c.readChatMessage(e)
		case "chat:delete":
			if c.User == nil {
				continue
			}
			mid, exists := e.Params["id"].(string)
			if _, err := primitive.ObjectIDFromHex(mid); !exists || err != nil {
				log.Warning("chat:delete requires a valid message id.")
				continue
			}
			channel, exists := e.Params["chan"].(string)
			if !exists {
				log.Debugf("chat:message requires a chan.")
				continue
			}
			m := M{
				Channel: "chat:" + channel,
				Content: SocketEvent{
					Event: "delete",
					Params: map[string]interface{}{
						"id": mid,
					},
				}.encode(),
			}
			id, _ := primitive.ObjectIDFromHex(mid)
			_, _ = ledis.SAdd([]byte(m.Channel+":deleted"), []byte(id.Hex()))
			ToChan <- m
		case "chat:ban":
			if c.User == nil {
				continue
			}
			if !c.User.HasRole("admin", "developer") {
				log.Debugf("chat:ban requires a higher privileges.")
				continue
			}
			uid, exists := e.Params["userId"].(string)
			if _, err := primitive.ObjectIDFromHex(uid); !exists || err != nil {
				log.Debugf("chat:ban requires a valid user id.")
				continue
			}
			id, _ := primitive.ObjectIDFromHex(uid)
			events.In <- events.NewBanFlag(id)
		case "chat:star":
			if c.User == nil {
				continue
			}
			msg, exists := e.Params["message"].(map[string]interface{})
			if !exists {
				log.Debugf("chat:star requires a valid message.")
				continue
			}
			channel, exists := e.Params["chan"].(string)
			if !exists {
				log.Debugf("chat:message requires a chan.")
				continue
			}
			go func() {
				m := M{
					Channel: "chat:" + channel,
					Content: SocketEvent{
						Event:  "star",
						Params: safeChatParams(msg),
					}.encode(),
				}
				featuredM <- m
			}()
		}
	}
	log.Infof("read worker stopped	user=%s", c.String())
}

func (c *Client) String() string {
	if c.User != nil {
		usr := *c.User
		return fmt.Sprintf("%s:%s", usr.Id, usr.UserName)
	}
	if c.Raw != nil {
		return fmt.Sprintf("ipAddr:%s", c.Raw.RemoteAddr())
	}
	return fmt.Sprintf("%p", c)
}

// finish client connection.
func (c *Client) finish() {
	var uid *primitive.ObjectID
	if c.User != nil {
		uid = &c.User.Id
		// Decouple user last seen update for a faster finish call
		go func() {
			err := user.LastSeenAt(deps.Container, *uid, time.Now())
			if err != nil {
				log.Error(err)
			}
		}()
	}
	// Close the channel so readWorker stops.
	close(c.Read)
	addresses.Delete(c.Raw.RemoteAddr())
	log.Infof("socket closed	id=%s | address=%s | userId=%v", c.Raw.ID(), c.Raw.RemoteAddr(), uid)

	// Clean up pointers.
	c.User = nil
	c.Channels = nil
	sockets.Delete(c.Raw.ID())
	c.Raw = nil

	// Acknowledge connected client in counters.
	counters <- c
}

func (c *Client) readAuth(e SocketEvent) {
	token, exists := e.Params["token"].(string)
	if !exists {
		log.Warning("could not authenticate socket client: missing token")
		return
	}

	signed, err := jwt.Parse(token, func(passed_token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		log.Warningf("could not parse socket client token: %v", err)
		return
	}

	claims := signed.Claims.(jwt.MapClaims)
	id, _ := primitive.ObjectIDFromHex(claims["user_id"].(string))
	usr, err := user.FindId(deps.Container, id)
	if err != nil {
		log.Errorf("could not find user from socket token: %v", err)
		return
	}

	c.User = &usr
	go func(id primitive.ObjectID) {
		err := user.LastSeenAt(deps.Container, id, time.Now())
		if err != nil {
			log.Error(err)
		}
	}(usr.Id)
	event := SocketEvent{
		Event: "auth:my",
		Params: map[string]interface{}{
			"user": usr.Self(),
		},
	}
	c.SafeWrite(event.encode())
	counters <- c
}

func (c *Client) readAuthClean(e SocketEvent) {
	c.User = nil
	c.SafeWrite(SocketEvent{
		Event: "auth:cleaned",
	}.encode())
	counters <- c
}

type chatMessage map[string]interface{}

func (c chatMessage) GetContent() string {
	return c["msg"].(string)
}

func (c chatMessage) UpdateContent(content string) content.Parseable {
	c["msg"] = content
	return c
}

func (c chatMessage) GetParseableMeta() map[string]interface{} {
	meta := make(map[string]interface{})
	meta["id"] = c["id"]
	meta["related"] = "chat"
	meta["user_id"] = c["userId"]
	return meta
}

func (c *Client) readChatMessage(e SocketEvent) {
	if c.User == nil {
		return
	}
	msg, exists := e.Params["msg"].(string)
	if !exists || len(msg) == 0 || len(msg) > 255 {
		log.Debugf("chat:message requires a valid message.")
		return
	}
	var channel string
	channel, exists = e.Params["chan"].(string)
	if !exists {
		log.Warning("chat:message requires a chan.")
		return
	}
	mid := primitive.NewObjectID()
	chatM := chatMessage{
		"msg":    html.EscapeString(msg),
		"userId": c.User.Id,
		"from":   c.User.UserName,
		"avatar": c.User.Image,
		"at":     time.Now(),
		"id":     mid,
	}
	pre, err := content.Preprocess(deps.Container, chatM)
	if err != nil {
		log.Errorf("could not preprocess chat message, err: %v", err)
		return
	}
	chatM = pre.(chatMessage)
	post, err := content.Postprocess(deps.Container, chatM)
	if err != nil {
		log.Errorf("could not postprocess chat message, err: %v", err)
		return
	}
	chatM = post.(chatMessage)
	m := M{
		ID:      &mid,
		Channel: "chat:" + channel,
		Content: SocketEvent{
			Event:  "message",
			Params: safeChatParams(chatM),
		}.encode(),
	}
	ToChan <- m
	now := time.Now()
	last := *c.lastRead
	log.Debugf("client chat message, lastRead = %v", now.Sub(last))
	if now.Sub(last) < 300*time.Millisecond {
		c.seqHits++
	} else {
		c.seqHits = 0
	}

	// Update last input time from client.
	c.lastRead = &now
	if c.seqHits >= 4 {
		log.Infof("spam rate exceeded, sending sys flag, client = %+v", c)
		c.sysFlag("spam")
	}
	time.Sleep(time.Millisecond * 60)
	timetrace := elapsed("caching message")
	ledisdb := deps.Container.LedisDB()
	var (
		buf bytes.Buffer
		n   int64
	)
	enc := gob.NewEncoder(&buf)
	err = enc.Encode(m)
	if err != nil {
		log.Debug("[err] Cannot encode for cache", err)
	}
	n, err = ledisdb.RPush([]byte(m.Channel), buf.Bytes())
	if err != nil {
		log.Debug("[err] Cannot encode for cache", err)
	}
	if n >= 50 {
		_, _ = ledisdb.LPop([]byte(m.Channel))
	}
	timetrace()
}

func (c *Client) readListen(e SocketEvent) {
	channel, exists := e.Params["chan"].(string)
	if !exists {
		log.Warning("could not join channel: missing id")
		return
	}
	c.Channels.Store(channel, c.Raw.Channel(channel))
	c.SafeWrite(SocketEvent{
		Event: "listen:ready",
		Params: map[string]interface{}{
			"chan": channel,
		},
	}.encode())

	// When a user listens to a chat channel additional business logic needs to be executed
	if channel[0:4] == "chat" {
		err := c.enterChatChannel(channel)
		if err != nil {
			log.Errorf("failed entering room	channel=%s	err=%v", channel, err)
		}
	}

	// Acknowledge connected client in counters.
	counters <- c
}

func (c *Client) enterChatChannel(channel string) error {
	parts := strings.Split(channel, ":")
	// A channel for a private conversation between two users looks like this: chat:u:user1:user2
	if len(parts) > 3 && parts[1] == "u" {
		if c.User == nil {
			return errors.New("cannot enter private users channel")
		}
		peer := false
		for _, part := range parts[1:] {
			if c.User.Id.Hex() == part {
				peer = true
				break
			}
		}
		if !peer {
			return errors.New("not a member of this private channel")
		}
	}
	ledis := deps.Container.LedisDB()
	prev, err := ledis.LRange([]byte(channel), 0, 50)
	if err != nil {
		log.Error(err)
		return nil
	}
	for _, encoded := range prev {
		var msg M
		dec := gob.NewDecoder(bytes.NewBuffer(encoded))
		err := dec.Decode(&msg)
		if err != nil {
			log.Warningf("cannot decode previous chat message, err is: %v", err)
			continue
		}
		if msg.ID != nil {
			n, err := ledis.SIsMember([]byte(channel+":deleted"), []byte(msg.ID.Hex()))
			if n == 1 || err != nil {
				continue
			}
		}
		content, ok := safeChatContent(msg.Content)
		if !ok {
			log.Warningf("cannot decode previous chat message content, skipping it")
			continue
		}
		if ch, ok := c.Channels.Load(channel); ok && c != nil {
			ch.(*glue.Channel).Write(content)
		}
	}
	return nil
}

func (c *Client) sysFlag(reason string) {
	if c.User == nil {
		return
	}
	flag, err := flags.UpsertFlag(deps.Container, flags.Flag{
		UserID:    c.User.Id,
		RelatedTo: "chat",
		Content:   "System has sent this flag.",
		Reason:    reason,
	})
	if err != nil {
		log.Errorf("sysFlag failed, userId = %s | relatedTo: chat | reason: %s", c.User.Id, reason)
		log.Error(err)
		return
	}
	events.In <- events.NewFlag(flag.ID)
}

// SafeWrite to client (from nil pointers)
func (c *Client) SafeWrite(data string) {
	if c.Raw != nil {
		c.Raw.Write(data)
	}
}

func (c *Client) send(packed []M) {
	for _, m := range packed {
		if m.Channel == "" {
			c.SafeWrite(m.Content)
			continue
		}
		if m.Channel[0:4] == "user" {
			if c.User == nil {
				continue
			}
			id, err := primitive.ObjectIDFromHex(m.Channel[5:])
			if err != nil {
				log.Debugf("invalid userId in packed messages sending, chan = %s", m.Channel)
				continue
			}
			if id == c.User.Id {
				c.SafeWrite(m.Content)
			}
		}

		if c, exists := c.Channels.Load(m.Channel); exists && c != nil {
			c.(*glue.Channel).Write(m.Content)
		}
	}
}
