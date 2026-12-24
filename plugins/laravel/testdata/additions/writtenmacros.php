<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

class WritingBuilder extends Builder
{
    public static function add(\Closure $macro): void
    {
        static::$macros['nothing'] = $macro;
    }
}
