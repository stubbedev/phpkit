<?php

namespace App;

use Illuminate\Config\Repository;
use Illuminate\Mail\Mailables\Content;
use Illuminate\Routing\UrlGenerator;
use Illuminate\Support\Facades\Config;

class Uses
{
    public function all(Repository $config, UrlGenerator $url, string $any): array
    {
        return [
            config('app.name'), config('app.name', 'home'), $config->get(default: 'app.name', key: 'app.nested.deep'),
            Config::get('mail.default'), \Config::get('app.locales'), route('admin.users.store'), $url->signedRoute('home'),
            view('shop.cart'), new Content(text: 'home'), new Content('shop.cart'), new Content(html: 'home'),
            __('cart.items.one'), __('shop::labels.price'), __('Log in'), env('APP_KEY'), config($any), strlen('app.name'),
            [config("app.name")], config(['app.name' => 1]),
        ];
    }
}
