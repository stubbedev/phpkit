<?php

namespace App\EventListener;

use App\Message\OrderPaid;
use Symfony\Component\EventDispatcher\Attribute\AsEventListener;

#[AsEventListener(event: 'kernel.request')]
#[AsEventListener(event: 'order.paid', method: 'byName')]
final class PaidListener
{
    public function onKernelRequest(object $event): void
    {
    }

    public function byName(object $event): void
    {
    }

    #[AsEventListener]
    public function byType(OrderPaid $event): void
    {
    }

    public function never(OrderPaid $event): void
    {
    }
}
