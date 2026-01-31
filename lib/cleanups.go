package lib

import (
	"regexp"
)

var Cleanups = map[string]func(string) string{
	// Amazon
	"https?://(www\\.)?amazon\\..*?(/.*?)?/[gd]p/.*": func(url string) string {
		url += "/"
		// re := regexp.MustCompile("^https?://(www\\.)?amazon\\.(.*?)(/.*?)?/[gd]p/(.*?)[/?]")
		re := regexp.MustCompile("^https?://(www\\.)?amazon\\.(.*?)(/.*?)?/(dp|gp/product)/(.*?)[/?]")
		// re := regexp.MustCompile("^https?://(www\\.)?amazon\\.(.*?)(/.*?)?/(dp|gp)(/product)?/(.*?)[/?]") // not sure if dp can have /product, in case uncomment this and adjust the indexes
		match := re.FindStringSubmatch(url)[2:]
		tld := match[0]
		productID := match[3]
		return "https://www.amazon." + tld + "/dp/" + productID
	},
	// Spotify
	"https?://open\\.spotify\\.com/(track|playlist|album|episode|show|artist)/.*": func(url string) string {
		url += "/"
		re := regexp.MustCompile("^https?://open\\.spotify\\.com/(track|playlist|album|episode|show|artist)/(.*?)[/?]")
		match := re.FindStringSubmatch(url)[1:]
		mediaType := match[0]
		mediaID := match[1]
		return "https://open.spotify.com/" + mediaType + "/" + mediaID
	},
	// Reddit
	"https?://(www\\.)?reddit\\.com/r/.*/comments/.*": func(url string) string {
		url += "/"
		re := regexp.MustCompile("^https?://(www\\.)?reddit\\.com/r/(.*?)/comments/(.*?)[/?]")
		match := re.FindStringSubmatch(url)[2:]
		subreddit := match[0]
		postID := match[1]
		re = regexp.MustCompile("^https?://(www\\.)?reddit\\.com/r/.*/comments/.*?/comment/(.*?)[/?]")
		match = re.FindStringSubmatch(url)
		if len(match) > 0 {
			commentID := match[2]
			return "https://www.reddit.com/r/" + subreddit + "/comments/" + postID + "/comment/" + commentID
		}
		return "https://www.reddit.com/r/" + subreddit + "/comments/" + postID
	},
	// YouTube
	"https?://(www|m)\\.youtube\\.com/watch.*\\?.*v=.*": func(url string) string {
		params := parseGet(url)
		res := "https://youtu.be/" + params["v"]
		if playlist, ok := params["list"]; ok {
			res += "?list=" + playlist
		}
		if time, ok := params["t"]; ok {
			res += "?t=" + time
		}
		return res
	},
	// Instagram
	"https?://www\\.instagram\\.com/(p|reel)/.*": func(url string) string {
		url += "/"
		re := regexp.MustCompile("^https?://www\\.instagram\\.com/(p|reel)/(.*?)/")
		match := re.FindStringSubmatch(url)[2:]
		contentID := match[0]
		return "https://www.instagram.com/p/" + contentID
	},
}
