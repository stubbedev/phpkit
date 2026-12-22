<?php

namespace ApartItems;

final class Document
{
    /** @var array<'j'|'q', array<int, string>|non-empty-array{v?: string}> */
    private array $links = [];

    /**
     * @param array<int, array<string, int>> $included
     * @param array{version?: string, meta?: array<string, string>} $jsonapi
     * @return array{included?: array<int, array<string, int>>, jsonapi?: array{version?: string, meta?: array<string, string>}}
     */
    public function parts(array $included, array $jsonapi): array
    {
        return array_filter([
            'included' => $included,
            'jsonapi' => $jsonapi,
        ]);
    }

    /**
     * @param array<int, string> $names
     * @param non-empty-array{v?: string} $versioned
     */
    public function store(array $names, array $versioned): void
    {
        $this->links = ['j' => $names, 'q' => $versioned];
    }

    /** @return array<'j'|'q', array<int, string>|non-empty-array{v?: string}> */
    public function links(): array
    {
        return $this->links;
    }
}
