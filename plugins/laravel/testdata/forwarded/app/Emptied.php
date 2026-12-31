<?php

namespace App;

use Illuminate\Support\Collection;

final class Emptied
{
    public function chunk(int $size, callable $callback): void
    {
        $callback(new Collection([]));
    }
}
