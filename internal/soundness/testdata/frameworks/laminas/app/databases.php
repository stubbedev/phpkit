<?php

namespace App;

use Laminas\Db\Adapter\Adapter;
use Laminas\Db\Adapter\ParameterContainer;
use Laminas\Db\ResultSet\ResultSet;

function databases(int $id): void
{
    $adapter = new Adapter(['driver' => 'Pdo_Sqlite', 'database' => ':memory:']);
    $created = $adapter->query('CREATE TABLE a (id INTEGER, name TEXT)', Adapter::QUERY_MODE_EXECUTE);
    $inserted = $adapter->query('INSERT INTO a VALUES (?, ?)', [$id, 'x']);
    $statement = $adapter->query('SELECT * FROM a');
    $prepared = $adapter->query('SELECT * FROM a', Adapter::QUERY_MODE_PREPARE);
    $executed = $prepared->execute();
    $rows = $adapter->query('SELECT * FROM a', 'execute');
    $filtered = $adapter->query('SELECT * FROM a WHERE id = ?', [$id]);
    $contained = $adapter->query('SELECT * FROM a WHERE id = ?', new ParameterContainer([$id]));
    $typed = $adapter->query('SELECT * FROM a', Adapter::QUERY_MODE_EXECUTE, new ResultSet());
}
