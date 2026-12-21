<?php
namespace Illuminate\Routing;

class RoutingServiceProvider extends \Illuminate\Support\ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton('url', function ($app): UrlGenerator {
            $routes = $app['router']->getRoutes();

            return new UrlGenerator($routes);
        });
        $this->app->extend('url', function (UrlGenerator $url, $app) {
            $app->rebinding('routes', function ($app, $routes) {
                return $routes;
            });

            return $url;
        });
    }
}
