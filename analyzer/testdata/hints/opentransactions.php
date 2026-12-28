<?php

namespace OpenTransactions;

interface Connection
{
    public function beginTransaction(): void;

    public function commit(): void;

    public function rollBack(): void;

    public function insert(string $table, array $row): void;
}

interface Begun
{
    public function commit(): void;

    public function rollBack(): void;
}

interface Database
{
    public function beginTransaction(): Begun;

    public function run(string $query): void;
}

final class Orders
{
    public function __construct(private Connection $connection, private \PDO $pdo)
    {
    }

    public function connection(): Connection
    {
        return $this->connection;
    }

    public function exceptionOnly(array $row): void
    {
        $this->connection->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
        } catch (\Exception $e) {
            $this->connection->rollBack();
            throw $e;
        }
    }

    public function narrower(array $row): void
    {
        try {
            $this->connection()->beginTransaction();
            $this->connection()->insert('orders', $row);
            $this->connection()->commit();
        } catch (\LogicException | \PDOException $e) {
            $this->connection()->rollBack();
        } catch (\ErrorException) {
            echo 'database';
        }
    }

    public function anyThrowable(array $row): void
    {
        $this->connection->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
        } catch (\Throwable $e) {
            $this->connection->rollBack();
            throw $e;
        }
    }

    public function errorApart(array $row): void
    {
        $this->connection->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
        } catch (\Exception $e) {
            $this->connection->rollBack();
            throw $e;
        } catch (\Error $e) {
            $this->connection->rollBack();
            throw $e;
        }
    }

    public function inFinally(array $row): void
    {
        $done = false;
        $this->connection->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
            $done = true;
        } catch (\Exception $e) {
            throw new \RuntimeException('failed', 0, $e);
        } finally {
            if (!$done) {
                $this->connection->rollBack();
            }
        }
    }

    public function alsoInFinally(array $row): void
    {
        $this->connection->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
        } catch (\Exception $e) {
            $this->connection->rollBack();
        } finally {
            $this->release();
        }
    }

    public function caughtAround(array $row): void
    {
        try {
            $this->connection->beginTransaction();
            try {
                $this->connection->insert('orders', $row);
                $this->connection->commit();
            } catch (\Exception $e) {
                $this->connection->rollBack();
            }
        } catch (\Throwable) {
            $this->release();
        }
    }

    public function onlyBuiltins(): void
    {
        $this->pdo->beginTransaction();
        try {
            $this->pdo->exec('DELETE FROM orders');
            $this->pdo->commit();
        } catch (\PDOException $e) {
            $this->pdo->rollBack();
            throw $e;
        }
    }

    public function prepared(string $name): void
    {
        $this->pdo->beginTransaction();
        try {
            $query = $this->pdo->prepare('DELETE FROM orders WHERE name = ?');
            $query->execute([trim($name), (new \DateTimeImmutable())->format('c')]);
            $this->pdo->commit();
        } catch (\PDOException $e) {
            $this->pdo->rollBack();
            throw $e;
        }
    }

    public function unknownStatement($query): void
    {
        $this->pdo->beginTransaction();
        try {
            $query->execute();
            $this->pdo->commit();
        } catch (\PDOException $e) {
            $this->pdo->rollBack();
        }
    }

    public function onlySteps(): void
    {
        try {
            $this->connection->beginTransaction();
            $this->connection->beginTransaction();
            $this->connection->rollBack();
            $this->connection->commit();
        } catch (\Exception $e) {
            $this->connection->rollBack();
        }
    }

    public function anotherRollsBack(Connection $other, array $row): void
    {
        $this->connection->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
        } catch (\DomainException) {
            $other->rollBack();
        } catch (\RuntimeException) {
            $this->release();
        }
    }

    public function computedBefore(array $row): void
    {
        try {
            $name = $this->table($row);
            $this->pdo->beginTransaction();
            $this->pdo->exec('DELETE FROM ' . $name);
            $this->pdo->commit();
        } catch (\Exception $e) {
            $this->pdo->rollBack();
        }
    }

    public function computedWithin(array $row): void
    {
        try {
            $this->pdo->beginTransaction();
            $this->pdo->exec('DELETE FROM ' . $this->table($row));
            $this->pdo->commit();
        } catch (\Exception $e) {
            $this->pdo->rollBack();
        }
    }

    public function begunElsewhere(array $row): void
    {
        try {
            $this->connection->insert('orders', $row);
            $this->connection->commit();
        } catch (\Exception $e) {
            $this->connection->rollBack();
        }
    }

    public function anotherConnection(Connection $other, array $row): void
    {
        $other->beginTransaction();
        try {
            $this->connection->insert('orders', $row);
            $other->commit();
        } catch (\Exception $e) {
            $this->connection->rollBack();
        }
    }

    private function release(): void
    {
        $this->connection->rollBack();
    }

    private function table(array $row): string
    {
        return \count($row) > 3 ? 'orders' : 'lines';
    }
}

function begunObject(Database $database): void
{
    $transaction = $database->beginTransaction();
    try {
        $database->run('DELETE FROM orders');
        $transaction->commit();
    } catch (\Exception $e) {
        $transaction->rollBack();
        throw $e;
    }
}

function linked(\mysqli $link, callable $work): void
{
    mysqli_begin_transaction($link);
    try {
        $work($link);
        mysqli_commit($link);
    } catch (\mysqli_sql_exception $e) {
        mysqli_rollback($link);
    }
}

function closedOnTheWay(callable $work): void
{
    $pdo = new \PDO('sqlite::memory:');
    $pdo->beginTransaction();
    try {
        $work($pdo);
        $pdo->commit();
    } catch (\Exception $e) {
        $pdo->rollBack();
    }
}

function inClosure(Connection $connection, array $row): \Closure
{
    return static function () use ($connection, $row): void {
        $connection->beginTransaction();
        try {
            $connection->insert('orders', $row);
            $connection->commit();
        } catch (\Exception $e) {
            $connection->rollBack();
        }
    };
}
