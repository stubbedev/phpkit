<?php

namespace Acme;

final class Orders
{
    /** @var array<int, string> */
    private array $found = [];

    public function __construct(private \PDO $db)
    {
    }

    public function find(int|string $id, string $order): ?string
    {
        $this->found[$id] ??= (string) $this->db->query("select name from orders where id = $id order by $order")->fetchColumn();

        return $this->found[$id];
    }

    public function forget(int $id): void
    {
        unset($this->found[$id]);
    }
}

function show(Orders $orders): void
{
    $order = $_GET['order'] ?? 'id';
    echo $orders->find(1, trim($order));
}
