<?php

namespace Features\Enums;

use function PHPStan\dumpType;

interface HasLabel
{
    public function label(): string;
}

enum Suit: string implements HasLabel
{
    case Hearts = 'H';
    case Spades = 'S';

    const Wild = self::Spades;
    public const DEFAULT = 'H';

    public function label(): string
    {
        dumpType($this->name);
        dumpType($this->value);
        dumpType(self::Wild);

        return ucfirst(strtolower($this->name));
    }

    public static function pick(): self
    {
        return self::Hearts;
    }
}

enum Unit
{
    case A;
    case B;
}

enum Number: int
{
    case One = 1;
    case Two = 2;
}

function types(string $s, int $i, Suit $suit, Unit $unit, Number $number): void
{
    dumpType(Suit::Hearts);
    dumpType(Suit::Hearts->value);
    dumpType(Suit::Hearts->name);
    dumpType(Suit::from($s));
    dumpType(Suit::from('H'));
    dumpType(Suit::tryFrom($s));
    dumpType(Suit::tryFrom('S'));
    dumpType(Suit::tryFrom('X'));
    dumpType(Suit::cases());
    dumpType(Unit::cases());
    dumpType(Suit::Wild);
    dumpType(Suit::DEFAULT);
    dumpType(Suit::pick());
    dumpType($suit->value);
    dumpType($suit->name);
    dumpType($number->value);
    dumpType($suit->label());
    dumpType($unit->name);
    dumpType($suit instanceof HasLabel);
    dumpType($suit instanceof \BackedEnum);
    dumpType($unit instanceof \UnitEnum);
    dumpType($unit instanceof \BackedEnum);
    dumpType($suit::class);
    dumpType($suit::cases());
    dumpType(Number::from($i));
    if ($suit === Suit::Hearts) {
        dumpType($suit);
    } else {
        dumpType($suit);
        dumpType($suit->value);
    }
}

function errors(Suit $suit, Unit $unit): void
{
    Suit::Clubs;
    Suit::from(5);
    Suit::tryFrom([]);
    Unit::from('A');
    $unit->value;
    $suit->missing;
    new Suit();
    $suit->value = 'x';
    $suit->name = 'x';
    clone $suit;
    Suit::Hearts->missing();
    Unit::A->label();
    if ($suit === Suit::Hearts || $suit === Suit::Spades) {
        return;
    }
    if (Suit::Hearts === Unit::A) {
        return;
    }
}

enum Unimplemented implements HasLabel
{
    case A;
}

function shapes(): void
{
    dumpType(array_column(Suit::cases(), 'value', 'name'));
    dumpType(array_column(Suit::cases(), 'name'));
    dumpType(array_map(fn (Suit $s): string => $s->value, Suit::cases()));
}

enum Lines: int
{
    case A = __LINE__;
    case B = 118;
}
