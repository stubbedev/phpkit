<?php

namespace Illuminate\Database\Eloquent;

/**
 * @template TKey of array-key
 * @template TModel
 */
class Collection
{
    /** @return array<TKey, TModel> */
    public function all(): array {}
}
