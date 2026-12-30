<?php
namespace App\Http;

use Illuminate\Http\Request;

function input(Request $request): void
{
    $all = $request->query();
    $none = $request->query(null);
    $one = $request->query('page');
    $named = $request->header(key: 'accept');
    $default = $request->header(default: 'none');
}
