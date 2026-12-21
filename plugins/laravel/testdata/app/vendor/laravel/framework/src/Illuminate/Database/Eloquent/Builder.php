<?php
namespace Illuminate\Database\Eloquent;

/**
 * @template TModel of \Illuminate\Database\Eloquent\Model
 * @mixin \Illuminate\Database\Query\Builder
 */
class Builder
{
    /** @return $this */
    public function where(string $column, mixed $value = null)
    {
        return $this;
    }

    /** @return TModel|null */
    public function first()
    {
        return null;
    }

    /** @return \Illuminate\Database\Eloquent\Collection<int, TModel> */
    public function get()
    {
    }

    /** @return TModel */
    public function create(array $attributes = [])
    {
    }

    /**
     * @param  callable(\Illuminate\Support\Collection<int, TModel>, int): mixed  $callback
     */
    public function chunk(int $count, callable $callback): bool
    {
        return true;
    }

    public function __call($method, $parameters)
    {
    }
}
