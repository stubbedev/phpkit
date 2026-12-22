<?php
namespace Illuminate\Database\Eloquent;

/**
 * @template TModel of \Illuminate\Database\Eloquent\Model
 * @mixin \Illuminate\Database\Query\Builder
 */
class Builder
{
    /** @use \Illuminate\Database\Concerns\BuildsQueries<TModel> */
    use \Illuminate\Database\Concerns\BuildsQueries;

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

    /** @return ($id is (\Illuminate\Contracts\Support\Arrayable<array-key, mixed>|array<mixed>) ? \Illuminate\Database\Eloquent\Collection<int, TModel> : TModel|null) */
    public function find($id, $columns = ['*'])
    {
    }

    /** @return \Illuminate\Database\Eloquent\Collection<int, TModel> */
    public function findMany($ids, $columns = ['*'])
    {
    }

    /** @return \Illuminate\Database\Eloquent\Collection<int, TModel> */
    public function hydrate(array $items)
    {
    }

    /** @return TModel */
    public function create(array $attributes = [])
    {
    }

    /** @return int<0, max> */
    public function increment($column, $amount = 1, array $extra = [])
    {
    }

    public function __call($method, $parameters)
    {
    }
}
