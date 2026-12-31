<?php

namespace Illuminate\Database\Eloquent;

class SoftDeletingScope
{
    /** @param Builder<*> $builder */
    public function extend(Builder $builder): void
    {
        $builder->macro('restore', static function (Builder $builder) {
            return 1;
        });
    }
}
