<?php

namespace Checks\Instantiation;

abstract class Shape
{
    public function __construct(int $sides)
    {
        echo $sides;
    }
}

class Square extends Shape
{
}

final class Vault
{
    private function __construct()
    {
    }
}

enum Suit
{
    case Hearts;
}

class Comment
{
    public function __construct(string $text)
    {
        echo $text;
    }
}

class Doc extends Comment
{
}

/**
 * @param class-string<Shape> $shape
 * @param class-string<Square> $square
 * @param class-string<Vault> $vault
 * @param class-string<Suit> $suit
 * @param 'Checks\Instantiation\Shape' $named
 */
function build(string $shape, string $square, string $vault, string $suit, string $named, Vault $object, bool $doc): void
{
    new $shape('three');
    new $square('four');
    new $vault();
    new $suit();
    new $named(3);
    new $object();
    $class = $doc ? Doc::class : Comment::class;
    new $class(1);
}
