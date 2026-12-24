<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

function asked(Builder $builder): bool
{
    return $builder->hasMacro('nothing');
}
