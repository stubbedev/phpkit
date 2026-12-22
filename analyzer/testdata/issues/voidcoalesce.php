<?php

namespace App\VoidCoalesce;

function report(): void
{
    echo 1;
}

final class Mailer
{
    public function send(): void
    {
        echo 1;
    }

    public static function flush(): void
    {
        echo 1;
    }
}

function statements(?int $known, bool $flag, Mailer $mailer): void
{
    $known ?? report();
    $known ?? $mailer->send();
    $known ?? Mailer::flush();
    $flag && ($known ?? report());
    @($known ?? report());
    $flag && report();
    $flag || $mailer->send();
    $flag ? report() : Mailer::flush();
    match ($flag) {
        true => report(),
        false => $mailer->send(),
    };
}
