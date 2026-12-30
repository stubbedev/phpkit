<?php

namespace Shop;

abstract class Document
{
    protected string $language = 'en';

    public function title(): string
    {
        return 'Document';
    }

    public function printed(): string
    {
        return $this->title();
    }

    public function dropped(): void
    {
    }
}
