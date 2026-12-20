<?php

namespace NullableReceiver;

class Mailer
{
    public function send(int $priority): void
    {
    }
}

function deliver(?Mailer $mailer): void
{
    $mailer->send('high');
    $mailer->queue();
}
