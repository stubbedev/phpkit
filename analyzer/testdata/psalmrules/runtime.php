<?php

declare(strict_types=1);

namespace Runtime;

use PDO;
use PDOStatement;

interface Signals
{
    /** @return list<\SIG*> */
    public function malformed(): array;
}

final class Sources implements Signals
{
    public function sources(PDO $db, PDOStatement $rows, object $object): void
    {
        $host = $_SERVER['HTTP_HOST'];
        $field = $_POST['a'];
        $attribute = $db->getAttribute(PDO::ATTR_DRIVER_NAME);
        foreach ($rows->fetchAll(PDO::FETCH_ASSOC) as $row) {
            $cell = $row['a'];
        }
        foreach (get_object_vars($object) as $name => $value) {
            echo strlen($name);
        }
        echo gettype([$host, $field, $attribute]);
    }

    public function malformed(): array
    {
        return [];
    }

    public function afterMalformed(mixed $value): void
    {
        $before = $value;
        $this->malformed();
        $after = $value;
    }
}
