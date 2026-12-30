<?php

namespace App\Controllers;

use CodeIgniter\Controller;
use CodeIgniter\Events\Events;

final class Orders extends Controller
{
    public function show(int $id): string
    {
        Events::trigger('paid', $id);

        return '';
    }
}
