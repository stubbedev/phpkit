<?php

namespace App\Instantiation;

class Open
{
    public static function make(): static
    {
        return new static();
    }
}

final class Closed
{
    public static function make(): static
    {
        return new static();
    }
}

/** @phpstan-consistent-constructor */
class Consistent
{
    public function __construct(int $size = 0)
    {
    }

    public static function make(): static
    {
        return new static();
    }
}

class FinalConstructor
{
    final public function __construct()
    {
    }

    public static function make(): static
    {
        return new static();
    }
}

class Changeable
{
    public function __construct(int $size = 0)
    {
    }

    public static function make(): static
    {
        return new static();
    }
}

class Unchecked
{
    public function __construct(int $size)
    {
    }

    public static function wrong(): static
    {
        return new static('large');
    }

    public static function none(): static
    {
        return new static();
    }
}

/** @phpstan-consistent-constructor */
class Checked
{
    public function __construct(int $size)
    {
    }

    public static function wrong(): static
    {
        return new static('large');
    }

    public static function none(): static
    {
        return new static();
    }
}
