<?php

namespace Illuminate\Support;

class DefaultProviders
{
    protected $providers;

    public function __construct(?array $providers = null)
    {
        $this->providers = $providers ?: static::load();
    }
}
