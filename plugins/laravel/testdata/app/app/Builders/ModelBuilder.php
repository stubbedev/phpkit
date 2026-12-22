<?php
namespace App\Builders;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

/**
 * @template TModel of Model
 * @extends Builder<TModel>
 */
class ModelBuilder extends Builder
{
    public function trending(): static
    {
        return $this;
    }
}
