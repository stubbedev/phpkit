<?php

namespace Illuminate\Support;

class DefaultProviders
{
    protected $providers;

    public function __construct(?array $providers = null)
    {
        $this->providers = $providers ?: [
            \Illuminate\Auth\AuthServiceProvider::class,
            \Illuminate\Bus\BusServiceProvider::class,
            \Illuminate\View\ViewServiceProvider::class,
        ];
    }

    public function merge(array $providers)
    {
        $this->providers = array_merge($this->providers, $providers);

        return new static($this->providers);
    }
}
