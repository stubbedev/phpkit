<?php

namespace Shop;

const GRACE = Terms::DAYS + 1;

function grace(): int
{
    return GRACE;
}

function guessed($terms): int
{
    return $terms::DAYS;
}
