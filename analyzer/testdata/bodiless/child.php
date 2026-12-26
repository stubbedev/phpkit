<?php

namespace Bodiless;

final class SetSometimes extends Sometimes
{
    private int $size;

    #[\Override]
    protected function prepare(): void
    {
        $this->size = 1;
    }

    public function size(): int
    {
        return $this->size;
    }
}

final class SetEitherWay extends Either
{
    private int $size;

    #[\Override]
    protected function prepare(): void
    {
        $this->size = 1;
    }

    public function size(): int
    {
        return $this->size;
    }
}

final class SetAlways extends Always
{
    private int $size;

    #[\Override]
    protected function prepare(): void
    {
        $this->size = 1;
    }

    public function size(): int
    {
        return $this->size;
    }
}

final class SetByTrait extends Always
{
    use Prepares;

    private int $size;

    public function size(): int
    {
        return $this->size;
    }
}

final class SetByParentCall extends Either
{
    private int $size;

    public function __construct()
    {
        parent::__construct(true);
    }

    #[\Override]
    protected function prepare(): void
    {
        $this->size = 1;
    }

    public function size(): int
    {
        return $this->size;
    }
}

function readerName(Reader $reader): int
{
    $found = [];
    $reader->count($found);
    foreach ($reader->names() as $key => $value) {
        $found[$key] = $value;
    }
    return $reader->name() === 'other' || label() === 'other' ? 1 : \count($found);
}
