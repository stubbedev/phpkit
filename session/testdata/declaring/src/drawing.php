<?php

namespace Shape;

function drawing(Figure $any, Square $square, Tile $tile, Drawn $drawn)
{
    try {
        $all = [$any->held(), $square->held(), $tile->held(), $any->size(), $square->draw('a'), $drawn->draw('b', 2)];
    } catch (Broken $e) {
        $all = [$e->getMessage()];
    }
    $all[] = $tile->both();
    $all[] = $square->name;
    $all[] = $square->next();

    return $all;
}

function reaching(Tile $tile)
{
    return [$tile->missing(), $tile->missed, Tile::ABSENT, $tile->hidden(), $tile instanceof Named, $tile instanceof \Countable];
}
