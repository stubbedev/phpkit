<?php

namespace App\EventListener;

use App\Message\OrderPaid;
use Symfony\Component\EventDispatcher\EventSubscriberInterface;

final class Subscriber implements EventSubscriberInterface
{
    public static function getSubscribedEvents(): array
    {
        return [
            OrderPaid::class => 'onPaid',
            'kernel.response' => [['onResponse', 10], ['afterResponse']],
        ];
    }

    public function onPaid(OrderPaid $event): void
    {
    }

    public function onResponse(): void
    {
    }

    public function afterResponse(): void
    {
    }
}
