<?php

namespace App;

use Doctrine\Bundle\DoctrineBundle\Attribute\AsDoctrineListener;
use Doctrine\Bundle\DoctrineBundle\Attribute\AsEntityListener;

#[AsDoctrineListener(event: 'onFlush')]
#[AsEntityListener(event: 'postUpdate', method: 'changed', entity: Order::class)]
class OrderListener
{
    public function prePersist(Order $order): void
    {
    }

    public function onFlush(object $args): void
    {
    }

    public function changed(Order $order): void
    {
    }
}
