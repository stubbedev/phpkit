<?php

namespace Shop;

#[\AllowDynamicProperties]
abstract class Document
{
    protected string $language = 'da';

    public function title(): string
    {
        return 'A document';
    }

    public function printed(): string
    {
        return strtoupper($this->title());
    }
}
