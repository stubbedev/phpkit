<?php

namespace Illuminate\Database\Eloquent;

abstract class Model
{
    /** @return Builder<static> */
    public static function query()
    {
        return (new static())->newQuery();
    }

    /** @return Builder<static> */
    public function newQuery()
    {
        return $this->newEloquentBuilder(new \Illuminate\Database\Query\Builder());
    }

    /** @return Builder<static> */
    public function newEloquentBuilder($query)
    {
        return new Builder($query, $this);
    }

    public static function resolveRelationUsing($name, \Closure $callback): void
    {
    }

    public function hasNamedScope($scope)
    {
        return method_exists($this, 'scope' . ucfirst($scope));
    }

    public function callNamedScope($scope, array $parameters = [])
    {
        return $this->{'scope' . ucfirst($scope)}(...$parameters);
    }

    /** @return array<string, mixed> */
    public function toArray()
    {
        return [];
    }

    public function __call($method, $parameters)
    {
        return $this->newQuery()->$method(...$parameters);
    }

    public static function __callStatic($method, $parameters)
    {
        return (new static())->$method(...$parameters);
    }
}
