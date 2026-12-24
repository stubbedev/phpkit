<?php

namespace App\LaterClasses;

/** @param array{session: \Openssl\Session} $held */
function resumed(\Openssl\Session $session, ?\Openssl\Session $maybe, array $held): void
{
    $session->isResumable();
    $maybe?->isResumable();
    $held['session']->isResumable();
    \Openssl\Session::import('x');
}

function unknown(\Nope\Session $session): void
{
    $session->isResumable();
    \Nope\Session::import('x');
}
