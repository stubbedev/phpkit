<?php

namespace ReadBefore;

function made(Thrower $thrower): void
{
    $thrower->make();
}

function held(Box $box, Filler $filler): int
{
    if ($box->held === null) {
        return 0;
    }
    $filler->look($box);
    return $box->held;
}
