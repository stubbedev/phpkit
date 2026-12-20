<?php

namespace Features;

enum Suit: string
{
    case Hearts = 'H';
    case Spades = 'S';

    public function color(): string
    {
        return match ($this) {
            self::Hearts => 'Red',
            self::Spades => 'Black',
        };
    }

    public static function fromChar(string $char): self
    {
        return self::from($char);
    }
}

final readonly class Point
{
    public function __construct(public int $x, public int $y)
    {
    }

    public function withX(int $x): static
    {
        return new static($x, $this->y);
    }
}

class Temperature
{
    public private(set) int $celsius = 0;

    public int $fahrenheit {
        get => intdiv($this->celsius * 9, 5) + 32;
        set(int $value) {
            $this->celsius = intdiv(($value - 32) * 5, 9);
        }
    }
}

function features(Suit $suit, ?Point $point, Temperature $temperature): string
{
    $length = strlen(...);
    $count = $length('abc');
    $x = $point?->x;
    $padded = str_pad(string: 'a', length: 3, pad_string: '-');
    $temperature->fahrenheit = 100;
    return $suit->color() . $count . $x . $padded . $suit->value;
}

function never_returns(): never
{
    throw new \LogicException();
}
