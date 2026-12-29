<?php

namespace Edges\Providers;

use Edges\Support\SetsKeys;
use Illuminate\Support\ServiceProvider;

abstract class BaseProvider extends ServiceProvider
{
    use SetsKeys;

    protected const NAME = 'base';

    public function register(): void
    {
        $this->mark('registered');
        config([static::NAME . '.self' => self::NAME, static::NAME . '.class' => static::class]);
        $this->extra();
    }

    protected function extra(): void
    {
        config([static::NAME . '.extra' => 'inherited']);
    }
}
