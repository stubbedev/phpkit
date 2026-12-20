<?php

namespace App\NoConstructor;

final class Plain
{
}

class Open
{
    public static function make(): static
    {
        return new static(1);
    }
}

final class Closed
{
    public static function make(): static
    {
        return new static(1);
    }

    public static function same(): self
    {
        return new self(1, 2);
    }
}

abstract class Base
{
}

interface Shape
{
}

/** @param class-string<Plain> $plain */
function run(string $plain): void
{
    $a = new Plain(1);
    $b = new $plain(1);
    $c = new Plain();
    $d = new class (1) {
    };
    $e = new Base(1);
    $f = new Shape(1);
    $name = 'App\NoConstructor\Plain';
    $g = new $name(1);
}
