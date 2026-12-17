package main
import "fmt"


// Subsystem Class 
type Post interface {
	publish()
}

type InstagramPost struct {
}

func (i *InstagramPost) publish() {
    fmt.Println("Publishing your post to Instagram")
}

type TikTokPost struct {
}

func (t *TikTokPost) publish() {
    fmt.Println("Publishing your video to TikTok")
}

type  TwitterPost struct {
}

func (t *TwitterPost) publish() {
    fmt.Println("Publishing your tweet to Twitter")
}

// Facade
type Publisher struct {
}

func newPublisher() *Publisher {
	return &Publisher{}
}

func(p *Publisher) postToInstagram() {
	
}

func(p *Publisher) postToTikTok() {
	
}

func(p *Publisher) postToTwitter() {
	
}

func main() {
	publisher := newPublisher()

	publisher.postToInstagram()
	publisher.postToTikTok()
	publisher.postToTwitter()
}

