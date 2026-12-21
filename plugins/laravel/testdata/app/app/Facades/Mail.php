<?php
namespace App\Facades;

use App\Services\Mailer;
use Illuminate\Support\Facades\Facade;

/**
 * @method static void queue(string $to)
 */
class Mail extends Facade
{
    protected static function getFacadeAccessor(): string
    {
        return Mailer::class;
    }
}
