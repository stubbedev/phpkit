<?php

namespace Illuminate\Mail;

class Mailable
{
    public string $subject = '';

    /** @param array<string, mixed> $data */
    public function view(string $view, array $data = []): static
    {
        return $this;
    }
}
