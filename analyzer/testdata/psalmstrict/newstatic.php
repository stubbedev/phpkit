<?php

namespace NewStatic;

class Odds
{
    /**
     * @param int<1, max>|null $of
     */
    public function __construct(protected float $chances, protected ?int $of = null, protected string $name = '')
    {
        if ($of !== null && $of < 1) {
            throw new \RangeException('nothing to draw from');
        }
    }

    public static function of(float $chances, ?int $of): static
    {
        return new static($chances, $of);
    }

    public static function whole(float $chances): static
    {
        return new static($chances, 1, 'whole');
    }

    public static function unknown(mixed $chances): static
    {
        return new static($chances);
    }

    public static function decoded(string $name): static
    {
        return new static(0.5, 1, \base64_decode($name, true));
    }

    public static function named(?string $name): static
    {
        return new static(0.5, name: $name);
    }

    public static function forgotten(): static
    {
        return new static();
    }

    public static function dynamic(string $class, ?int $of): object
    {
        return new $class(0.5, $of);
    }
}

/** @phpstan-consistent-constructor */
class Consistent
{
    public function __construct(protected int $size)
    {
    }

    public static function sized(?int $size): static
    {
        return new static($size);
    }
}
