<?php

namespace App;

use App\Models\Product;
use Illuminate\Mail\Mailables\Content;
use Illuminate\Support\Facades\View;

class Pages
{
    public function show(Product $product, int $count): mixed
    {
        $title = 'One';

        return view('shop.page', ['product' => $product, 'only' => true] + compact('title'))->with('count', $count)->with(['tags' => ['a']]);
    }

    public function other(?Product $found): mixed
    {
        return View::make('shop.page', ['product' => $found, 'count' => 'many', 'title' => 'Two', 'tags' => ['b' => 1]]);
    }

    public function mail(Product $product): Content
    {
        return new Content(with: ['product' => $product, 'sent' => true], view: 'shop.mail');
    }
}
