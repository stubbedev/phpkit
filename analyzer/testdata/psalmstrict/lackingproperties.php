<?php

namespace App\LackingProperties;

final class Item
{
    public int $size = 1;
}

final class Gap
{
}

final class Hole
{
}

function lacking(Item|Gap|Hole $any, Gap|\Closure $few): void
{
    var_dump($any->size, $few->size);
    $any->size = 2;
}
