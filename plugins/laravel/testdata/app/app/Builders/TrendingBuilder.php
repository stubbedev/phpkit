<?php
namespace App\Builders;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

/** @extends Builder<Model> */
class TrendingBuilder extends Builder
{
    public function trending(): static
    {
        return $this;
    }

    public function popular(): int
    {
        return 1;
    }

    protected function hidden(): int
    {
        return 1;
    }
}
