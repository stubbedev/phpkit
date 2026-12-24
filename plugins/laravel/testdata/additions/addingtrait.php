<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

trait Adds
{
    public static function add(): void
    {
        static::macro('nothing', fn (): int => 1);
    }
}

class AddingBuilder extends Builder
{
    use Adds;
}
