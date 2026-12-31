<?php

namespace Store;

use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\Storage;

class Unknown
{
    public function routes(): void
    {
        route('hme');
        route('index');
        route('one');
        route('plain');
        route('first.second.third');
        route(Names::GONE);
        route('photos.comments.show');
        route('users.index');
        route('avatar.edit');
        route('books.index');
        route('kinds.a');
        route('paid');
        route('floors.roof');
        route('sign.sunrise');
        route('wing.west');
        app('bell.top');
        config('store.lamp');
    }

    public function others(): void
    {
        config('store.tax.rates');
        config('store.name.first');
        Config::get('store.gone');
        Auth::guard('api');
        Storage::disk('bill');
        Storage::disk(Disk::Lost);
        Route::middleware(['auth:admin', 'audit']);
        app('store.tills');
        app('ledgers');
        __('cart.ful');
    }
}
