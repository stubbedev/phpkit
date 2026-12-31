<?php

use Illuminate\Support\Facades\Route;
use Store\RouteName;

Route::get('/', fn () => null)->name('home');
Route::name('admin.')->prefix('admin')->middleware(['auth:web', 'can:refund,order'])->group(base_path('routes/admin.php'));
Route::group(['as' => 'area.'], function () {
    Route::group(['as' => 'inner.', 'middleware' => 'shop'], __DIR__.'/areas/inner.php');
    require __DIR__.'/areas/plain.php';
});
Route::name('first.')->name('second.')->get('/kept', fn () => null)->name('third');
Route::get('/enum', fn () => null)->name(RouteName::Cart->value);
Route::get('/const', fn () => null)->name(\Store\Names::ORDER);
Route::resource('photos.comments', 'CommentController')->shallow()->only(['index', 'show']);
Route::resource('admin/users', 'UserController', ['names' => ['index' => 'people'], 'except' => ['create', 'edit', 'store', 'destroy']]);
Route::name('shop')->resource('carts', 'CartController')->only('index')->names('baskets');
Route::apiSingleton('profile', 'ProfileController');
Route::singleton('avatar', 'AvatarController')->creatable()->except('edit');
Route::singletons(['cover' => 'CoverController']);
Route::apiResource('books', 'BookController')->parameters(['books' => 'book'])->scoped(['book' => 'slug'])->name('index', 'library');
foreach (['a', 'b'] as $kind) {
    Route::get("/$kind", fn () => null)->name('kinds.'.$kind.'.list');
}
