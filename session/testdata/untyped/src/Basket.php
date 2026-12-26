<?php

namespace Shop;

use Acme\Given\Given;

final class Basket
{
    private $lines = [];

    private $total;

    public function add(Price $price)
    {
        $this->lines[] = $price->amount();
        $this->total = $this->sum(0);

        return $this;
    }

    private function sum($from)
    {
        $sum = 0;
        for ($i = $from; $i < count($this->lines); $i++) {
            $sum += $this->lines[$i];
        }

        return $sum;
    }

    public function total()
    {
        return $this->total;
    }

    public function given()
    {
        return (new Given())->one();
    }

    public function down($left)
    {
        return $left > 0 ? (new Price(1))->up($left - 1) : 'down';
    }
}
