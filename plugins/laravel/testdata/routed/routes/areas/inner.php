<?php

use Illuminate\Support\Facades\Route;

Route::get('/inner', fn () => null)->name('one');
