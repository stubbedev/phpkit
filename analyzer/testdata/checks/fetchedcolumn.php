<?php

namespace Checks\FetchedColumn;

function kind(\PDO $pdo, string $query): string
{
    $statement = $pdo->query($query);
    if ($statement === false) {
        return 'none';
    }
    $value = $statement->fetchColumn();
    if (is_float($value)) {
        return 'float';
    }
    if (is_resource($value)) {
        return 'resource';
    }
    if (is_array($value)) {
        return 'array';
    }

    return is_int($value) ? 'int' : 'other';
}

$pdo = new \PDO('sqlite::memory:');
print(kind($pdo, 'SELECT 1.5') . ' ' . kind($pdo, 'SELECT 1'));
