<?php

namespace Shape;

function calling()
{
    $list = [1];
    fill($list, 'x');
    $made = make('tile');

    return [$list, twice(3), $made->area(), strlen('abc'), absent(1), count([1, 2])];
}

function quad(Quad $quad)
{
    return [$quad->area(), new Quad(3), $quad instanceof Square];
}

function unknown($any)
{
    $values = [3];
    $any->sorted($values);

    return $values;
}
