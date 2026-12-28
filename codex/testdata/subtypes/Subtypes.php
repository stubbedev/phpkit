<?php

namespace Subtypes;

interface Shape
{
    public function area(): float;
}

interface Solid extends Shape
{
}

abstract class Base implements Shape
{
    abstract public function area(): float;

    public function name(): string { return 'base'; }
}

class Square extends Base
{
    public function area(): float { return 1.0; }
}

final class Tile extends Square
{
}

trait Rounded
{
    public function area(): float { return 3.14; }
}

final class Disc extends Base
{
    use Rounded;

    public function name(): string { return 'disc'; }
}

enum Unit: int implements Shape
{
    case One = 1;

    public function area(): float { return 1.0; }
}

class_alias(Square::class, 'Subtypes\Box');

final class Crate extends Box
{
    public function area(): float { return 6.0; }
}

final class Lonely
{
}

$sheet = new class extends Square {
    public function area(): float { return 9.0; }
};

class Room
{
    use Lit;
}

final class Cellar extends Room
{
}

trait Lit
{
    public function light(): void {}
}
