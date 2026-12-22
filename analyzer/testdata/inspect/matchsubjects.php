<?php

declare(strict_types=1);

namespace Inspect\MatchSubjects;

enum Suit
{
    case Hearts;
    case Spades;
}

final class Board
{
    public function __construct(public readonly Suit $suit, private ?Suit $trump)
    {
    }

    public function trump(): ?Suit
    {
        return $this->trump;
    }

    public function hue(): string
    {
        return match ($this->suit) {
            Suit::Hearts => 'red',
            Suit::Spades => 'black',
        };
    }

    public function name(): ?string
    {
        return match ($this->trump()) {
            Suit::Hearts => 'hearts',
            Suit::Spades => 'spades',
            null => null,
        };
    }
}
