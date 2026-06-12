# Practice project gator

Project to practice: golang, sql, http.client

# Requiered

1. Postgresql database
  1. Create a database `gator`
  2. Create a user `gator` and assign to database
2. Go installed
3. goose : `go install goose`

# run locally

Clone this repo and then run `go build .` or `go run .`

# configuration

you need to copy this directory .gatorconfig.json in your home directory and edit the connection string to connect to a local postgresql server

`cd sql/schema`

create tables required for the project

`goose postgres "connection string" up`

# install

`go install https://github.com/hanspr/gator`

# Basic usage

`gator <command> <arguments>`

or

`go run . <command> <arguments>`

List of commands, arguments, and actions

|Command   |Arguments    |Action                                                                                                    |Example                      |
|----------|-------------|----------------------------------------------------------------------------------------------------------|-----------------------------|
|reset     |             |delete all data                                                                                           |`gator reset`                |
|register  |user name    |register a user                                                                                           |`gator register pedro`       |
|login     |user mame    |login an existing gator user                                                                              |`gator login pedro`          |
|users     |             |list existing users                                                                                       |`gator users`                |
|addfeed   |url          |add a rss url to a list of feeds to follow                                                                |`gator addfeed https://...`  |
|feeds     |             |list existing feeds in gator                                                                              |`gator feeds`                |
|browse    |`n` integer  |list the top must rescent `n` feeds                                                                       |`gator browse 5`             |
|follow    |url          |follow an existing feed                                                                                   |`gator follow url`           |
|unfollow  |url          |remove url from my list of prefered feeds                                                                 |`gator unfollow http://....` |
|followgin |             |show list of url feeds being followed by my user                                                          |`gator following`            |
|agg       |`#s, #m, #h` |loop every `#` units of time (`s`econds, `m`inutes, `h`ours) and download feeds, type Ctrl-C to exit loop |`gator agg 5s`               |

