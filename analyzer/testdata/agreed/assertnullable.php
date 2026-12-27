<?php

namespace Agreed\AssertNullable;

final readonly class Source
{
    /** @var non-empty-string */
    private ?string $nullable;

    /** @var non-empty-string */
    private string $never;

    /**
     * @param ?non-empty-string $nullable
     * @param non-empty-string $never
     */
    public function __construct(?string $nullable, string $never)
    {
        $this->nullable = $nullable;
        $this->never = $never;
    }

    /** @phpstan-assert-if-true !null $this->nullable */
    public function hasNullable(): bool
    {
        return $this->nullable !== null;
    }

    /** @phpstan-assert-if-true !null $this->never */
    public function hasNever(): bool
    {
        return $this->never !== 'a';
    }
}
