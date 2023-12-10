import React from 'react';

import { Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material';
import { render } from 'react-dom';
import { CacheProvider } from '@emotion/react';
import createCache, { EmotionCache } from '@emotion/cache';
import { AlertReasonJson, AlertReasonTestJson, TreeJson } from './server_json';
import { DisableTestButton } from './disable_button';
import BugReportIcon from '@mui/icons-material/BugReport';


interface ReasonSectionProps {
    failure_bbid: string;
    tree: TreeJson;
    reason: AlertReasonJson | null | undefined;
    bugs: Bug[];
}

interface Bug {
    id: string;
}

const codeSearchLink = (t: AlertReasonTestJson): string => {
    let query = t.test_name;
    if (t.test_name.includes('#')) {
        // Guessing that it's a java test; the format expected is
        // test.package.TestClass#testMethod. For now, just split around the #
        let split = t.test_name.split('#');

        if (split.length > 2) {
            console.error('invalid java test name', t.test_name);
        } else {
            query = split[0] + ' function:' + split[1];
        }
    }
    return `https://cs.chromium.org/search/?q=${encodeURIComponent(query)}`;
}

const historyLink = (t: AlertReasonTestJson): string => {
    const project = encodeURIComponent(t.realm.split(':', 2)[0]);
    const testId = encodeURIComponent(t.test_id);
    const query = encodeURIComponent('VHASH:' + t.variant_hash);
    return `https://ci.chromium.org/ui/test/${project}/${testId}?q=${query}`;
}

interface SimilarFailuresLinkProps {
    test: AlertReasonTestJson
}
const SimilarFailuresLink = ({ test }: SimilarFailuresLinkProps) => {
    const [project, algorithm, id] = test.cluster_name.split('/', 3);
    if (algorithm.startsWith('rules')) {
        return <a style={{ display: 'inline-flex', alignItems: 'center' }} href={`https://luci-analysis.appspot.com/p/${project}/rules/${id}`} target="_blank"><BugReportIcon />  Bug</a>;
    }
    return <a href={`https://luci-analysis.appspot.com/p/${project}/clusters/${algorithm}/${id}`} target="_blank">Similar Failures</a>;
}

interface TestFailureRowProps {
    test: AlertReasonTestJson;
    tree: TreeJson;
    bugs: Bug[];
    failure_bbid: string;
}

const TestFailureRow = ({ test, tree, bugs, failure_bbid }: TestFailureRowProps) => {
    const currentRate = test.cur_counts.total_results == 0 ? undefined : 1 - (test.cur_counts.unexpected_results / test.cur_counts.total_results);
    const previousRate = test.prev_counts.total_results == 0 ? undefined : 1 - (test.prev_counts.unexpected_results / test.prev_counts.total_results);
    const cellColor = (rate: number | undefined) => {
        if (rate === undefined) {
            return undefined;
        }
        if (rate > 0.98) {
            return '#b2dfdb';
        }
        if (rate < 0.02) {
            return '#ffebee';
        }
        return '#ffecb3';
    }

    return <TableRow hover>
        <TableCell>{test.test_name}</TableCell>
        <TableCell sx={{ backgroundColor: cellColor(currentRate) }}>
            {currentRate === undefined ?
                'No longer running' :
                `${Math.round(currentRate * 100)}% Passing (${test.cur_counts.total_results - test.cur_counts.unexpected_results}/${test.cur_counts.total_results})`
            }
        </TableCell>
        <TableCell>{test.regression_end_position} - {test.regression_start_position}</TableCell>
        <TableCell sx={{ backgroundColor: cellColor(previousRate) }}>
            {previousRate === undefined ?
                'New test' :
                `${Math.round(previousRate * 100)}% Passing (${test.prev_counts.total_results - test.prev_counts.unexpected_results}/${test.prev_counts.total_results})`
            }
        </TableCell>
        <TableCell>
            {isChromiumTree(tree.name) ? <a href={codeSearchLink(test)} target="_blank">Code Search</a> : null}{' | '}
            <a href={historyLink(test)} target="_blank">History</a>{' | '}
            <SimilarFailuresLink test={test} />
        </TableCell>
        <TableCell>{isChromiumTree(tree.name) ? <DisableTestButton bugs={bugs} testName={test.test_name} testID={test.test_id} failure_bbid={failure_bbid} /> : null}</TableCell>
    </TableRow>;
}

const chromiumTrees = ['chromium', 'chromium.gpu', 'chromium.perf', 'chrome_browser_release'];
const isChromiumTree = (tree: string): boolean =>
    chromiumTrees.indexOf(tree) != -1;

export const ReasonSection = (props: ReasonSectionProps) => {
    if (!props.reason?.tests?.length) {
        return <>No test result data available.</>
    }
    return <>
        <Table size="small" sx={{ border: 'solid 1px rgb(224, 224, 224)' }}>
            <TableHead>
                <TableRow>
                    <TableCell>Failed Test</TableCell>
                    <TableCell>Current Pass Rate</TableCell>
                    <TableCell>Test Blamelist</TableCell>
                    <TableCell>Previous Pass Rate</TableCell>
                    <TableCell>Links</TableCell>
                    <TableCell>Actions</TableCell>
                </TableRow>
            </TableHead>
            <TableBody>
                {props.reason.tests?.map(t => <TestFailureRow test={t} tree={props.tree} bugs={props.bugs} failure_bbid={props.failure_bbid} />)}
                {props.reason.tests.length < props.reason.num_failing_tests &&
                    <TableRow>
                        <TableCell colSpan={100}>{props.reason.num_failing_tests - props.reason.tests.length} more failing tests not shown</TableCell>
                    </TableRow>
                }
            </TableBody>
        </Table>
    </>
}

export class SomReasonSection extends HTMLElement {
    cache: EmotionCache;
    child: HTMLSpanElement;
    props: ReasonSectionProps = {
        tree: null as unknown as TreeJson, // We do not render unless this has been set non-null.
        reason: null,
        bugs: [],
        failure_bbid: '',
    };

    constructor() {
        super();
        const root = this.attachShadow({ mode: 'open' });
        const parent = document.createElement('span');
        this.child = document.createElement('span');
        root.appendChild(parent).appendChild(this.child);
        this.cache = createCache({
            key: 'som-reason',
            container: parent,
        });
    }
    connectedCallback() {
        this.render();
    }

    set tree(value: TreeJson) {
        this.props.tree = value;
        this.render();
    }

    set reason(value: AlertReasonJson | null | undefined) {
        this.props.reason = value;
        this.render();
    }

    set bugs(value: Bug[]) {
        this.props.bugs = value;
        this.render();
    }

    set failure_bbid(value: string) {
        this.props.failure_bbid = value;
        this.render();
    }

    render() {
        if (!this.isConnected || !this.props.tree) {
            return;
        }
        render(
            <CacheProvider value={this.cache}>
                <ReasonSection {...this.props} />
            </CacheProvider>,
            this.child
        );
    }
}

customElements.define('som-reason-section', SomReasonSection);