<?php

namespace Shop;

final class Order
{
    public function run()
    {
        $basket = (new Basket())->add(new Price(2))->add(new Price(3));
        $total = $basket->total();
        $given = $basket->given();
        $down = $basket->down(3);
        $up = (new Price(1))->up(3);

        return [$total, $given, $down, $up];
    }
}
