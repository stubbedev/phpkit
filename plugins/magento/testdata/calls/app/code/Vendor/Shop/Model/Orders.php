<?php

namespace Vendor\Shop\Model;

use Magento\Framework\Event\ManagerInterface;

class Orders implements OrdersInterface
{
    public function __construct(private ManagerInterface $events)
    {
    }

    public function save(int $id): int
    {
        $this->events->dispatch('shop_order_saved', ['id' => $id]);

        return $id;
    }

    public function clean(): void
    {
    }

    public function consume(string $message): void
    {
    }
}
