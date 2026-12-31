<?php

namespace Illuminate\Database\Eloquent;

abstract class Model
{
    /** @return Builder<static> */
    public static function query()
    {
        return new Builder();
    }
}
