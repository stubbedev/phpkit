<?php

namespace App;

function total(int ...$prices): int
{
    return array_sum($prices);
}
