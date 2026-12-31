<?php

namespace Illuminate\Database\Eloquent;

use Illuminate\Database\Concerns\BuildsQueries;

/** @template TModel of Model */
class Builder
{
    /** @use BuildsQueries<TModel> */
    use BuildsQueries;

    /**
     * @param string $column
     * @return $this
     */
    public function where($column, mixed $value = null)
    {
        return $this;
    }

    /** @return Collection<int, TModel> */
    public function get()
    {
        return new Collection(array_slice(\App\Post::rows(), 0, random_int(0, 3)));
    }
}
