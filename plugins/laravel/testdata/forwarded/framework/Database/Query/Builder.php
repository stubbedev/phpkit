<?php

namespace Illuminate\Database\Query;

use Illuminate\Database\Concerns\BuildsQueries;
use Illuminate\Support\Collection;
use Illuminate\Support\Traits\Macroable;

class Builder
{
    /** @use BuildsQueries<\stdClass> */
    use BuildsQueries;
    use Macroable {
        __call as macroCall;
    }

    /** @return Collection<int, \stdClass> */
    public function get()
    {
        return new Collection([]);
    }

    /** @return $this */
    public function orderBy(string $column)
    {
        return $this;
    }

    public function count(): int
    {
        return 0;
    }

    public function __call($method, $parameters)
    {
        if (static::hasMacro($method)) {
            return $this->macroCall($method, $parameters);
        }
        if (str_starts_with($method, 'where')) {
            return $this;
        }
        throw new \BadMethodCallException($method);
    }
}
