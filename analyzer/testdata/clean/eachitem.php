<?php

namespace App\EachItem;

class Point
{
    public int $x = 0;
    public string $name = '';
    /** @var list<string> */
    public array $tags = [];

    public function setX(int $x): void
    {
        $this->x = $x;
    }

    public function setName(string $name): void
    {
        $this->name = $name;
    }
}

function filled(Point $p): void
{
    foreach (['x' => 1, 'name' => 'a', 'tags' => ['b']] as $property => $value) {
        $p->$property = $value;
    }
}

function called(Point $p): void
{
    foreach (['setX' => 1, 'setName' => 'a'] as $method => $value) {
        $p->$method($value);
    }
}

function pairs(Point $p): void
{
    foreach ([['x', 1], ['name', 'a']] as [$property, $value]) {
        $p->$property = $value;
    }
    foreach ([['x', 2], ['name', 'b']] as $pair) {
        $p->{$pair[0]} = $pair[1];
    }
}

function nested(Point $p): void
{
    foreach ([['x' => 1], ['name' => 'a']] as $values) {
        foreach ($values as $property => $value) {
            $p->$property = $value;
        }
    }
}

function named(): string
{
    $out = '';
    foreach (['strtoupper' => 'a', 'abs' => 1] as $function => $argument) {
        $out .= $function($argument);
    }

    return $out;
}

function assigned(Point $p, bool $some): void
{
    foreach (['x' => 1, 'name' => 'a'] as $property => $value) {
        if ($some && $property === 'x') {
            continue;
        }
        $p->$property = $value;
    }
}
