<?php

namespace Shape;

function shelved(): int
{
    $rack = new Rack();
    $rack = null;

    return 1;
}

function holds(): int
{
    $kind = (new Holding())->kind;
    $crate = new Crate();
    $crate = null;

    return $kind;
}
