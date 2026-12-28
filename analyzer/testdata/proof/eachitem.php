<?php

namespace App\EachItem;

class Point
{
    public int $x = 0;
    public int $y = 0;
    public string $name = '';
}

function oneOfThem(Point $p): void
{
    foreach (['x' => 'one', 'y' => 2, 'name' => 'a'] as $property => $value) {
        $p->$property = $value;
    }
}

function several(Point $p): void
{
    foreach (['x' => 'one', 'y' => 2, 'name' => 3, 'missing' => 4] as $property => $value) {
        $p->$property = $value;
    }
}

function oftenAlike(Point $p): void
{
    foreach ([['x', 'one'], ['x', 'two'], ['x', 'three'], ['y', 1]] as [$property, $value]) {
        $p->$property = $value;
    }
}

function notAllApart(): void
{
    foreach ([['x', 1], ['y'], ['z']] as [$name, $value]) {
        echo $name, $value;
    }
}

function made(string $directory): void
{
    foreach (['given' => $directory, 'own' => 'x'] as $name => $made) {
        if (!mkdir($made)) {
            throw new \RuntimeException($name);
        }
        echo $name + 1;
    }
}
