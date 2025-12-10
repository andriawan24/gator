# Gator

A command line app for fetching RSS feed

## Requirements
- PostgreSQL for database
- Go language compiler

## How to Install
- Clone this project
- Open your terminal and go inside the directory
- Install the CLI app using `go install gator`

## How to use
- Create a config `.gatorconfig.json` using `touch ~/.gatorconfig.json`
- Use this template for the config file:
```json
{
 "db_url": "[Your PostgreSQL Link]",
 "current_user_name": ""
}
```
- Use these commands:
    - login [user]
    - register [user]
    - reset
    - feeds
