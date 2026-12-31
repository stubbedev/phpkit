<?php

use Illuminate\Support\Facades\Route;

Route::name('shop.')->group(function () {
    Route::get('/basket', fn () => null)->name('basket');
});
