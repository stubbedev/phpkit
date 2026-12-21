<?php
namespace Illuminate\View;

class ViewServiceProvider extends \Illuminate\Support\ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton('view', function ($app) {
            $factory = $this->createFactory($app);
            $factory->share('app', $app);

            return $factory;
        });
    }

    protected function createFactory($app)
    {
        return new Factory($app);
    }
}
