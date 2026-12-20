<?php

namespace App\CalledMethods;

final class Connection
{
    public function query(): string
    {
        return '';
    }
}

class Repository
{
    private ?Connection $connection = null;

    private ?string $name = null;

    public function find(): string
    {
        $this->connect();
        return $this->connection->query();
    }

    public function named(): string
    {
        $this->rename('x');
        return $this->name;
    }

    public function through(): string
    {
        $this->connectThrough();
        return $this->connection->query();
    }

    public function viaSelf(): string
    {
        self::connectFinal();
        return $this->connection->query();
    }

    private function connect(): void
    {
        if ($this->connection === null) {
            $this->connection = new Connection();
        }
    }

    private function rename(string $name): void
    {
        if ($name === '') {
            $this->name = 'anonymous';
            return;
        }
        $this->name = $name;
    }

    private function connectThrough(): void
    {
        $this->connect();
    }

    final public function connectFinal(): void
    {
        $this->connection = new Connection();
    }
}
