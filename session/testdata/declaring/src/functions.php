<?php

namespace Shape;

const LIMIT = 10;
const LIMIT_LOW = 1;
const SETTINGS = '/settings.php';
define('SHAPE_MODE', 'fast');

/** @return positive-int */
function twice(int $of): int
{
    return max(1, $of * 2);
}

function fill(array &$into, $with)
{
    $into[] = $with;
}

function make(string $name)
{
    return $name === 'tile' ? new Tile(1) : new Square(2);
}
