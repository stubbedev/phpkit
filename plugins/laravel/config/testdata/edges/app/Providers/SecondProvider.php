<?php

namespace Edges\Providers;

class SecondProvider extends BaseProvider
{
    protected const NAME = 'second';

    public function boot(): void
    {
        $this->markAll(['booted', 'done']);
    }

    protected function extra(): void
    {
        parent::extra();
        config(['second.extra' => config('second.extra') . ', overridden']);
    }
}
