<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Support;

/**
 * Explain / decision reason codes aligned with SRA plan §5.
 */
enum ReasonCode: string
{
    case State = 'state';
    case Wsb = 'wsb';
    case L1 = 'l1';
    case L2eUser = 'l2e_user';
    case L2eOrg = 'l2e_org';
    case L2d = 'l2d';
    case L2dOrgEdge = 'l2d_org_edge';
    case L3p = 'l3p';
    case L3c = 'l3c';
}
