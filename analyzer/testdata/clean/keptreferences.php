<?php

namespace KeptReferences;

function show(bool $same): void
{
    echo $same ? 'same ' : 'other ';
}

final class Keeper
{
    /** @var int */
    private mixed $kept = 0;
    /** @var list<int> */
    private array $list = [];

    public function keep(int &$given): void
    {
        $this->kept = &$given;
    }

    /** @param list<int> $given */
    public function keepList(array &$given): void
    {
        $this->list = &$given;
    }

    public function write(): void
    {
        $this->kept = 7;
        $this->list = [7];
    }

    public function kept(): int
    {
        return $this->kept;
    }
}

final class Setter
{
    public function set(int &$given): void
    {
        $given = 1;
    }

    public function run(): void
    {
        echo '';
    }
}

function afterWrite(Keeper $keeper): void
{
    $n = 1;
    $keeper->keep($n);
    $keeper->write();
    show($n === 1);
}

function afterListWrite(Keeper $keeper): void
{
    $list = [1];
    $keeper->keepList($list);
    $keeper->write();
    show($list === [1]);
}

function inLoop(Keeper $keeper): void
{
    $n = 1;
    $keeper->keep($n);
    foreach ([1, 2] as $_) {
        show($n === 1);
        $keeper->write();
    }
}

function bound(\PDOStatement $statement): string
{
    $name = 'a';
    $statement->bindParam(':name', $name);
    $statement->execute();
    return $name === 'a' ? 'same' : 'other';
}

function directly(Keeper $keeper): void
{
    $n = 1;
    $keeper->keep($n);
    $n = 2;
    show($n === 2);
}

function notKept(Setter $setter): void
{
    $n = 0;
    $setter->set($n);
    $n = 5;
    $setter->run();
    show($n === 5);
}

afterWrite(new Keeper());
afterListWrite(new Keeper());
inLoop(new Keeper());
directly(new Keeper());
notKept(new Setter());
