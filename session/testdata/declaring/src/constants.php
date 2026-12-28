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
 * @param LIMIT $one
 */
function named($one)
{
    $first = $one;

    return [$first];
}

/** @return list<LIMIT_*> */
function limits(): array
{
    return [];
}

function limited()
{
    return limits()[0];
}
