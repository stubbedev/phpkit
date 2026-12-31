<?php

namespace Illuminate\Mail\Mailables;

class Content
{
    public function __construct(public ?string $view = null, public ?string $html = null, public ?string $text = null, public ?string $markdown = null, public array $with = []) {}
}
