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
        $this->db->exec("delete from orders where id = $id");
    }
}

function show(Orders $orders): void
{
    $order = $_GET['order'] ?? 'id';
    echo $orders->find(1, trim($order));
}

trait Counted
{
}

class Basket
{
    use Counted;
}

class Gift extends Basket
{
}

function listed(string $names): array
{
    $clean = function (string $name) {
        return trim($name);
    };

    return array_map($clean, explode(',', $names));
}
