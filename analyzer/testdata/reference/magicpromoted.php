<?php

namespace MagicPromoted;

/**
 * @property string $entity
 */
final class Statement
{
    public function __construct(private string $entity)
    {
    }

    public function entity(): string
    {
        return $this->entity;
    }
}
