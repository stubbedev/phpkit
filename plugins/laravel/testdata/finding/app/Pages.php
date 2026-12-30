<?php

namespace App;

use Illuminate\Support\Facades\View;

class Pages
{
    public function shown(string $name): void
    {
        view('shop.cart');
        view('shop/cart');
        view('themed');
        view('located');
        view('kit::box');
        view('far::anything');
        view('unheard::of');
        view($name);
        view("shop.$name");
        View::exists('shop.absent');
    }

    public function missing(): void
    {
        view('shop.crat');
        view('shop');
        view('kit::bax');
        View::make('kit::shop.cart', ['a' => 1]);
        View::make(view: 'gone');
    }
}
