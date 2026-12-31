<?php

namespace Shop;

use Illuminate\Support\ServiceProvider;

abstract class Provider extends ServiceProvider
{
    public static $basket = 'shop.basket';
}
