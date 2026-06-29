Gator is a blog aggregator program. It requires Go and Postgres to run. It should be possible to install gator 
using the CLI command go install gator. Once installed, gator uses the following commands:
* register (name) - registers a new username
* login (name) - logins in with a different registered name
* reset - resets all users
* agg (time) - scrapes the users feeds ever specified time intervals
* follow (url) - Adds given url to a follow list of feeds
* addfeed (name) (url) - creates a new feed and adds it to the follow list
* following - prints out list of all followed feeds for current user
* unfollow (url) - removes any feeds with given url from follow list
* browse (optional limit) - prints posts from followed feeds
