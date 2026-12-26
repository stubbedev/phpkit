<?php

namespace App\ConstantItems;

class Values
{
    const MAP = ['number' => 1, 'text' => 'x', 'list' => [1, 2]];

    public int $number = self::MAP['number'];
    public int $wrongNumber = self::MAP['text'];
    /** @var list<int> */
    public array $numbers = [...self::MAP['list'], 3];
    /** @var list<string> */
    public array $texts = [...self::MAP['list'], 3];
}

enum Backed: int
{
    const VALUES = ['one' => 1, 'two' => 'zwei'];
    case One = self::VALUES['one'];
    case Two = self::VALUES['two'];
}

function defaults(int $right = Values::MAP['number'], int $wrong = Values::MAP['text']): int
{
    return $right + $wrong;
}
