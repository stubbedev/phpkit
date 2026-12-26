<?php

namespace Inspect\ConstantItems;

const TOP = ['a' => 1, 5 => 'five'];
const ITEM = TOP['a'];
const SPREAD = [...TOP, 'b' => 2];

class Known
{
    const MAP = ['k' => 1, 'l' => 'x', 'm' => [1, 2]];
    const ITEM = self::MAP['k'];
    const NESTED = self::MAP['m'][1];
    const JOINED = self::MAP['l'] . 'y';
    const OVERWRITTEN = ['first' => 0, 'k' => 'old', ...self::MAP, 'l' => 'new'];
    const NUMBERED = [...self::MAP['m'], 5, ...self::MAP['m']];
    const AFTER = [7 => 'seven', ...self::MAP['m']];
    const TWICE = [...self::NUMBERED, ...self::NUMBERED];
    const D1 = [...self::TWICE, ...self::TWICE, ...self::TWICE, ...self::TWICE];
    const D2 = [...self::D1, ...self::D1, ...self::D1, ...self::D1];
    const D3 = [...self::D2, ...self::D2, ...self::D2, ...self::D2];

    public int $number = self::MAP['k'];
    public string $text = self::MAP['l'];
}

enum Backed: int
{
    const VALUES = ['one' => 1];
    case One = self::VALUES['one'];
}

function read(int $given = Known::MAP['k']): array
{
    static $kept = [...Known::MAP['m']];

    return [
        ITEM, SPREAD, Known::ITEM, Known::NESTED, Known::JOINED, Known::OVERWRITTEN, Known::NUMBERED,
        Known::AFTER, Known::TWICE, Known::D3,
        Backed::One->value, $given, $kept,
    ];
}
