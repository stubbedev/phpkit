<?php

declare(strict_types=1);

namespace Quiet;

function uses(Price $price): void
{
    $price->doubled();
}
