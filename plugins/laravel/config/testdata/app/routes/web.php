<?php

use Illuminate\Support\Facades\Route;

Route::get('/', fn () => 'home');

config(['routes.loaded' => true]);
