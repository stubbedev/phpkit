<?php

namespace Edges\Support;

use Illuminate\Support\Facades\Config;

trait SetsKeys
{
    protected function mark(string $what, bool $value = true): void
    {
        Config::set(self::class . '.' . $what, $value);
        config()->set(static::NAME . '.' . $what, $value);
    }

    protected function markAll(array $all): void
    {
        foreach ($all as $at => $what) {
            $this->mark($what);
            $this->app['config']->set("order.{$at}", $what);
        }
    }
}
