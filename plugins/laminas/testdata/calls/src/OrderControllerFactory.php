<?php

namespace Shop;

use Laminas\ServiceManager\Factory\FactoryInterface;

final class OrderControllerFactory implements FactoryInterface
{
    public function __invoke($container, $requestedName, ?array $options = null)
    {
        return new OrderController($container->get('events'));
    }
}
