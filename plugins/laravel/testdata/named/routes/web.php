<?php

use Illuminate\Support\Facades\Route;

Route::get('/', fn () => view('home'))->name('home');
Route::view('/about', 'shop.cart')->middleware('web')->name('about');
Route::get('/unnamed', fn () => null);
Route::get('/old', ['as' => 'old', 'uses' => 'OldController@show']);
Route::name('admin.')->prefix('admin')->group(function () {
    Route::get('/', fn () => null)->name('index');
    Route::group(['as' => 'users.'], function () {
        Route::post('/users', fn () => null)->name('store');
    });
    Route::resource('shop/photos', 'PhotoController')->only(['index', 'show'])->names(['show' => 'photos.one']);
});
Route::apiResources(['books' => 'BookController', 'authors' => 'AuthorController']);
Route::singleton('profile', 'ProfileController')->except('edit')->names('me');
if (config('app.name')) {
    Route::get('/late', fn () => null)->name('la' . 'te');
}
