<?php

namespace Shape;

function constants()
{
    return [LIMIT, SHAPE_MODE, Square::SIDES, Tile::SIDES, Figure::LABEL, Tile::PEN, ABSENT_ONE];
}

/** @param Figure::* $of */
function pattern($of, Suit $suit)
{
    return match ($suit) {
        Suit::Hearts => $of,
        Suit::Spades => $suit->value,
    };
}

/**
 * @param list<LIMIT_*> $any
 * @param LIMIT $one
 */
function named(array $any, $one)
{
    $first = $any[0];
    $second = $one;

    return [$first, $second];
}
