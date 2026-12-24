<?php
namespace App\Builders;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

/**
 * @template TModel of Model
 * @extends Builder<TModel>
 */
class ForwardingBuilder extends Builder
{
    public function __call($method, $parameters)
    {
        return $this;
    }
}
