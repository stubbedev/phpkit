<?php

namespace App;

use Illuminate\Database\Query\Builder;
use Illuminate\Support\Collection;

final class Narrow extends Builder
{
    public function chunk($count, callable $callback)
    {
        return $callback(new Collection(), 1) !== false;
    }
}
