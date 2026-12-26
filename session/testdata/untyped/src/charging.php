<?php

namespace Shop;

function charge(int $parts): void
{
    settle($parts);
}
