<?php

namespace App\Controller;

use Symfony\Component\Routing\Annotation\Route;

/**
 * @Route("/archive", name="archive_")
 */
class ArchiveController
{
    /**
     * @Route("/{year}", name="year", methods={"GET", "HEAD"})
     */
    public function year(int $year): void
    {
    }

    /**
     * @Route("/old", methods="POST")
     */
    public function old(): void
    {
    }
}
