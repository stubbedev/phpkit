<?php

namespace Illuminate\Database\Eloquent\Relations;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Traits\Macroable;

/**
 * @template TRelatedModel of Model
 * @template TDeclaringModel of Model
 * @template TResult
 * @mixin Builder<TRelatedModel>
 */
abstract class Relation
{
    use Macroable {
        __call as macroCall;
    }

    /** @param Builder<TRelatedModel> $query */
    public function __construct(protected Builder $query)
    {
    }

    public function __call($method, $parameters)
    {
        if (static::hasMacro($method)) {
            return $this->macroCall($method, $parameters);
        }
        $result = $this->query->{$method}(...$parameters);

        return $result === $this->query ? $this : $result;
    }
}
