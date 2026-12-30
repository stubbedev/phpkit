<?php

namespace Shop;

use Laminas\EventManager\EventManagerInterface;
use Laminas\Mvc\Controller\AbstractActionController;

final class OrderController extends AbstractActionController
{
    public function __construct(private EventManagerInterface $events)
    {
    }

    public function payAction(): array
    {
        $this->events->trigger('paid', $this);

        return [];
    }
}
