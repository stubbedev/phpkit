<?php

namespace Illuminate\Database\Query;

use Illuminate\Database\Concerns\BuildsQueries;
use Illuminate\Support\Collection;

class Builder
{
    /** @use BuildsQueries<\stdClass> */
    use BuildsQueries;

    /** @return Collection<int, \stdClass> */
    public function get()
    {
        return new Collection(array_fill(0, random_int(0, 3), new \stdClass()));
    }
}
