<?php

namespace App;

final class Till
{
    public function total(Special $rate): int
    {
        return $rate->of(100);
    }

    public function count(object $list): int
    {
        return $list->of(1);
    }
}
