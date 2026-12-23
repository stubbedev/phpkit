<?php

namespace Objectoffsets;

final class Nothing
{
}

function show(Nothing $type): void
{
}

interface App
{
}

class Holder
{
    public function __construct(public App $app)
    {
    }

    public function b(): void
    {
        $this->app['config']['a'] = 'x';
        show($this->app);
        show($this->app['config']);
        $this->app['config']['b'] = 'x';
        show($this->app['config']);
    }

    public function c(App $app): void
    {
        $app['x']['a'] = 'x';
        show($app['x']);
        $app['z'] = 'x';
        show($app['z']);
        $app['z']['y'] = 'x';
        show($app['z']);
    }
}
