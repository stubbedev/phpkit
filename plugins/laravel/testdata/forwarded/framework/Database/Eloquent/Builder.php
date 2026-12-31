<?php

namespace Illuminate\Database\Eloquent;

use Illuminate\Database\Concerns\BuildsQueries;

/**
 * @template TModel of Model
 * @mixin \Illuminate\Database\Query\Builder
 */
class Builder
{
    /** @use BuildsQueries<TModel> */
    use BuildsQueries;

    protected $passthru = ['count', 'getconnection'];

    protected static $macros = [];

    protected $localMacros = [];

    /** @param TModel $model */
    public function __construct(protected \Illuminate\Database\Query\Builder $query, protected Model $model)
    {
    }

    /** @return $this */
    public function where(string $column, mixed $value = null)
    {
        return $this;
    }

    /** @return Collection<int, TModel> */
    public function get()
    {
        return new Collection([]);
    }

    public static function hasGlobalMacro($name)
    {
        return isset(static::$macros[$name]);
    }

    public function __call($method, $parameters)
    {
        if ($method === 'macro') {
            $this->localMacros[$parameters[0]] = $parameters[1];

            return;
        }
        if (isset($this->localMacros[$method])) {
            array_unshift($parameters, $this);

            return $this->localMacros[$method](...$parameters);
        }
        if (static::hasGlobalMacro($method)) {
            return (static::$macros[$method])(...$parameters);
        }
        if ($this->model->hasNamedScope($method)) {
            return $this->model->callNamedScope($method, [$this, ...$parameters]) ?? $this;
        }
        if (in_array(strtolower($method), $this->passthru)) {
            return $this->query->{$method}(...$parameters);
        }
        $this->query->{$method}(...$parameters);

        return $this;
    }

    public static function __callStatic($method, $parameters)
    {
        if ($method === 'macro') {
            static::$macros[$parameters[0]] = $parameters[1];
        }
    }
}
