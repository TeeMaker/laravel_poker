<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## My first Laravel project

I was eager to test out the new Laravel for go framework, so I decided to combine it with another project I've been putting off, making a card game.

( This was also my first solo project utilizing React )

## User Accounts

Register with a Name, Email and Password. Accounts are stored in the database with the passwords in a non-readable format.

## How to run
The app uses a postgres connection at postgres://postgres@127.0.0.1/laravel

With postgres running run:
~~~
> laravel migrate
~~~

In a separate terminal run:

~~~
> laravel reverb:start
~~~

to start a laravel reverb websocket server.

Set up reverb connection in .env

## Play the game

No table search has been added yet, so to play a game navigate to /tables/{id} where id is an int.

Example: localhost:8000/tables/1

Sit down at the table and play with the buttons, a hand automatically starts when two players are sat down.

Sit out or leave to stop getting delt in the next hand.

## AI usage

Claude code was used as a coding assitant in the project.

## Screen shots
![poker game](example_game.png)