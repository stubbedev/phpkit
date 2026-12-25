<?php

use Illuminate\Container\Container;
use Illuminate\Support\ServiceProvider;

final class FactoryProvider extends ServiceProvider
{
    public array $asked = [];

    public function loaded(mixed $paths): void
    {
        $this->loadFactoriesFrom($paths);
    }

    protected function callAfterResolving($name, $callback)
    {
        $this->asked[] = $name;
    }
}

$provider = new FactoryProvider(new Container());
$provider->loaded('a');
$provider->loaded(['a', 'b']);

return !class_exists('Illuminate\Database\Eloquent\Factory', true) && $provider->asked === ['Illuminate\Database\Eloquent\Factory', 'Illuminate\Database\Eloquent\Factory'];
