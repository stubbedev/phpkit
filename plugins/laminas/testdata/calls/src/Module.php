<?php

namespace Shop;

use Laminas\EventManager\EventManagerInterface;
use Mezzio\Application;

final class Module
{
    public function getConfig(): array
    {
        return ['controllers' => ['factories' => [OrderController::class => OrderControllerFactory::class]]];
    }

    public function onBootstrap(EventManagerInterface $events, Application $app): void
    {
        $events->attach('paid', [$this, 'onPaid']);
        $app->get('/ping', Ping::class);
    }

    public function onPaid(): void
    {
    }

    public function never(): void
    {
    }
}
