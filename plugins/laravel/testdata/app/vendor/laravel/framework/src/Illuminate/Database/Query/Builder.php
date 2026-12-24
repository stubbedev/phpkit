<?php
namespace Illuminate\Database\Query;

class Builder
{
    /** @use \Illuminate\Database\Concerns\BuildsQueries<\stdClass> */
    use \Illuminate\Database\Concerns\BuildsQueries;
    use \Illuminate\Support\Traits\Macroable {
        __call as macroCall;
    }

    /** @return $this */
    public function whereIn(string $column, array $values)
    {
        return $this;
    }

    /** @return $this */
    public function select($columns = ['*'])
    {
        $columns = func_get_args();
        return $this;
    }

    public function count(): int
    {
        return 0;
    }

    public function __call($method, $parameters)
    {
    }
}
