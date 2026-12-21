<?php
namespace Illuminate\Database\Eloquent\Relations;

/**
 * @template TRelatedModel of \Illuminate\Database\Eloquent\Model
 * @template TDeclaringModel of \Illuminate\Database\Eloquent\Model
 * @template TResult
 * @mixin \Illuminate\Database\Eloquent\Builder<TRelatedModel>
 */
abstract class Relation implements \Illuminate\Contracts\Database\Eloquent\Builder
{
    /** @return \Illuminate\Database\Eloquent\Collection<int, TRelatedModel> */
    public function get($columns = ['*'])
    {
    }

    public function __call($method, $parameters)
    {
    }
}
