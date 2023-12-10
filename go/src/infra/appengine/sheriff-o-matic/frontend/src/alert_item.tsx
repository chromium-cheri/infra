import React, { Fragment, createContext, useContext, useState } from 'react';

import { Accordion, AccordionDetails, AccordionSummary, Badge, Button, Chip, Divider, IconButton, InputAdornment, Menu, MenuItem, Table, TableBody, TableCell, TableHead, TableRow, TextField, Tooltip, Typography } from '@mui/material';
import { render } from 'react-dom';
import { CacheProvider } from '@emotion/react';
import createCache, { EmotionCache } from '@emotion/cache';
import { AlertBuilderJson, AlertJson, AnnotationJson, queryClient, BugQueueJson, BugJson, TreeJson, modalCache, EmotionCacheContext, BugId } from './server_json';
import BugReportIcon from '@mui/icons-material/BugReport';
import { ReasonSection } from './reason_section';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import NotificationsPausedIcon from '@mui/icons-material/NotificationsPaused';
import NotificationsIcon from '@mui/icons-material/Notifications';
import SearchIcon from '@mui/icons-material/Search';
import { QueryClientProvider, useMutation, useQuery } from 'react-query';
import { FileBugDialog, linkBug, unlinkBug } from './file_bug_dialog';
import { LuciBisectionResultSection } from './luci_bisection_result';


const shortTestName = (name: string | null | undefined): string | undefined => {
    if (!name) {
        return undefined;
    }
    const parts = name.split('/');
    let short = parts.pop();
    while (parts.length && short && short.length < 5) {
        short = parts.pop() + '/' + short;
    }
    if (short && short?.length <= 80) {
        return short;
    }
    return short?.slice(0, 77) + '...';
}

interface BugMenuProps {
    anchorEl: HTMLElement | null;
    onClose: () => void;
    alerts: AlertJson[];
    tableProps: AlertTableProps;
}
// TODO: unlink bug
// TODO: Dialog for linking bug in progress + error display
// TODO: Dialog to confirm multiple alert bug linking
// TODO: Unlink before linking to another bug + dialog to confirm it
const BugMenu = ({ anchorEl, onClose, alerts, tableProps }: BugMenuProps) => {
    const [linkBugOpen, setLinkBugOpen] = useState(false);
    const open = Boolean(anchorEl) && !linkBugOpen;
    const { tree, bugs, alertBugs } = tableProps;

    const isLinkedToBugs = alerts.filter(a => alertBugs[a.key]?.length > 0).length > 0;
    return <CacheProvider value={modalCache}>
        <Menu
            id="basic-menu"
            anchorEl={anchorEl}
            open={open}
            onClose={onClose}>
            {isLinkedToBugs ?
                <>
                    <MenuItem onClick={e => {
                        e.stopPropagation();
                        const promises: Promise<any>[] = []
                        for (const alert of alerts) {
                            promises.push(unlinkBug(tree, alert, alertBugs[alert.key]));
                        }
                        Promise.all(promises).then(() => onClose());
                    }}>Unlink bug {alerts.length != 1 && 'from all alerts'}</MenuItem>
                    <Divider />
                </> : null}
            {bugs.map(bug => <MenuItem key={bug.link} onClick={e => { e.stopPropagation(); linkBug(tree, alerts, `${bug.number}`).then(() => onClose()) }}>{bug.summary}</MenuItem>)}
            <Divider />
            <MenuItem onClick={e => { e.stopPropagation(); setLinkBugOpen(true); }}>Create bug...</MenuItem>
        </Menu>
        <FileBugDialog alerts={alerts} tree={tree} open={linkBugOpen} onClose={() => { setLinkBugOpen(false); onClose(); }} />
    </CacheProvider>;

}

interface ShadowTooltipProps {
    title: NonNullable<React.ReactNode>;
    children: React.ReactElement;
}

// A Tooltip that (should) display correctly when used in shadow DOM.
const ShadowTooltip = ({ title, children }: ShadowTooltipProps) => {
    return <Tooltip title={title}>
        {children}
    </Tooltip>;
    // This should work, but doesn't... leaving in to debug in a later CL.
    // const shadowCache = useContext(EmotionCacheContext);
    // return <CacheProvider value={modalCache}>
    //     <Tooltip title={title}>
    //         <CacheProvider value={shadowCache}>
    //             {children}
    //         </CacheProvider>
    //     </Tooltip>
    // </CacheProvider>
}
const chromiumTrees = ['chromium', 'chromium.gpu', 'chromium.perf', 'chrome_browser_release'];
const isChromiumTree = (tree: string): boolean =>
    chromiumTrees.indexOf(tree) != -1;
const stepRe = /Step \"([^\"]*)/;
interface BuilderItemProps {
    alert: AlertJson;
    tableProps: AlertTableProps;
    builder: AlertBuilderJson;
    expanded: boolean;
    onExpand: () => void;
}
export const BuilderItem = ({ alert, builder, expanded, onExpand, tableProps }: BuilderItemProps) => {
    const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);
    const failureCount = builder.first_failure_build_number == 0 ?
        undefined :
        builder.latest_failure_build_number - builder.first_failure_build_number + 1;
    const step = stepRe.exec(alert.title)?.[1];
    const snoozed = false;
    const numTestFailures = alert.extension?.reason?.num_failing_tests || 0;
    const firstTestFailureName = shortTestName(alert.extension?.reason?.tests?.[0].test_name);
    return <TableRow hover onClick={onExpand} sx={{ cursor: 'pointer' }}>
        <TableCell><IconButton>{expanded ? <ExpandMoreIcon /> : <ChevronRightIcon />}</IconButton></TableCell>
        <TableCell><a href={builder.url} target="_blank" onClick={e => e.stopPropagation()}>{builder.name}</a></TableCell>
        <TableCell>
            {step}
            {numTestFailures > 0 &&
                <span style={{ opacity: '0.7' }}>
                    {' '}{firstTestFailureName}
                    {numTestFailures > 1 && <> + {numTestFailures - 1} more</>}
                </span>}
        </TableCell>
        <TableCell>
            {failureCount && <>{failureCount} build{failureCount > 1 && 's'}:{' '}</>}
            <a href={builder.first_failure_url} target="_blank" onClick={e => e.stopPropagation()}>{builder.first_failure_build_number}</a>
            {builder.latest_failure_build_number != builder.first_failure_build_number ? <>
                {' - '}
                <a href={builder.latest_failure_url} target="_blank" onClick={e => e.stopPropagation()}>{builder.latest_failure_build_number}</a>
            </> : null}
        </TableCell>
        <TableCell>
            <a href={builder.first_failure_url + '/blamelist'} target="_blank" onClick={e => e.stopPropagation()}>
                {builder.first_failing_rev?.commit_position && builder.last_passing_rev?.commit_position ?
                    <>
                        {builder.first_failing_rev?.commit_position - builder.last_passing_rev?.commit_position} CL
                        {builder.first_failing_rev?.commit_position - builder.last_passing_rev?.commit_position > 1 && 's'}
                    </> :
                    'Blamelist'}
            </a>
        </TableCell>
        <TableCell>
            <div style={{ display: 'flex' }}>
                <ShadowTooltip title="Link bug">
                    <IconButton onClick={e => { e.stopPropagation(); setAnchorEl(e.currentTarget); }}><BugReportIcon /></IconButton>
                </ShadowTooltip>
                <BugMenu tableProps={tableProps} anchorEl={anchorEl} onClose={() => setAnchorEl(null)} alerts={[alert]} />

                <ShadowTooltip title="Snooze alert for 60 minutes">
                    <IconButton onClick={e => e.stopPropagation()}>{snoozed ? <NotificationsIcon /> : <NotificationsPausedIcon />}</IconButton>
                </ShadowTooltip>
            </div>
        </TableCell>
    </TableRow >;
}

interface AlertDetailsProps {
    tree: TreeJson;
    alert: AlertJson;
}

const AlertDetails = ({ alert, tree }: AlertDetailsProps) => {
    return <TableRow sx={{ backgroundColor: '#fafafc' }}>
        <TableCell></TableCell>
        <TableCell colSpan={100}>
            <div style={{ marginBottom: '10px', backgroundColor: '#fff' }}>
                <ReasonSection tree={tree} reason={alert.extension.reason} failure_bbid={''} bugs={[]}></ReasonSection>
                <LuciBisectionResultSection result={alert.extension.luci_bisection_result}></LuciBisectionResultSection>
            </div>
        </TableCell>
    </TableRow>;
}

interface AlertTableProps {
    tree: TreeJson;
    alerts: AlertJson[];
    bugs: Bug[];
    alertBugs: { [alertKey: string]: BugId[] };
}

const AlertTable = (props: AlertTableProps) => {
    const { tree, alerts, bugs, alertBugs } = props;
    if (!alerts) {
        return null;
    }
    const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);
    const [expanded, setExpanded] = useState({} as { [alert: string]: boolean });
    const [expandAll, setExpandAll] = useState(false);
    const toggleExpandAll = () => {
        const newValue = !expandAll;
        const copy = { ...expanded };
        alerts?.forEach(alert => {
            copy[alert.key] = newValue;
        });
        setExpandAll(newValue);
        setExpanded(copy);
    }

    return <Table size='small'>
        <TableHead>
            <TableRow>
                <TableCell><IconButton onClick={toggleExpandAll}>{expandAll ? <ExpandMoreIcon /> : <ChevronRightIcon />}</IconButton></TableCell>
                <TableCell>Failed Builder</TableCell>
                <TableCell>Failed Step</TableCell>
                <TableCell>Failed Builds</TableCell>
                <TableCell>Blamelist</TableCell>
                <TableCell>
                    <div style={{ display: 'flex' }}>
                        <ShadowTooltip title="Link bug to ALL alerts">
                            <IconButton onClick={e => { e.stopPropagation(); setAnchorEl(e.currentTarget); }}><BugReportIcon /></IconButton>
                        </ShadowTooltip>
                        <BugMenu anchorEl={anchorEl} onClose={() => setAnchorEl(null)} alerts={alerts} tableProps={props} />
                        <ShadowTooltip title="Snooze ALL alerts for 60 minutes">
                            <IconButton onClick={e => e.stopPropagation()}><NotificationsPausedIcon /></IconButton>
                        </ShadowTooltip>
                    </div>
                </TableCell>
            </TableRow>
        </TableHead>
        <TableBody>
            {alerts.map(alert => {
                // There should only be one builder, but we iterate the builders just in case.
                // It will result in some UI weirdness if there are ever more than one builder, but better
                // than not showing data.
                return <Fragment key={alert.key}>
                    {alert.extension.builders.map(builder => {
                        return <Fragment key={builder.name}>
                            <BuilderItem
                                alert={alert}
                                builder={builder}
                                expanded={expanded[alert.key]}
                                onExpand={() => {
                                    const copy = { ...expanded };
                                    copy[alert.key] = !copy[alert.key];
                                    setExpanded(copy);
                                }}
                                tableProps={props} />
                            {expanded[alert.key] && <AlertDetails tree={tree} alert={alert} key={alert.key + builder.name} />}
                        </Fragment>;
                    })}
                </Fragment>;
            })}
        </TableBody>
    </Table>
}

interface AlertGroupProps {
    tree: TreeJson;
    alerts: AlertJson[];
    groupName: string;
    groupDescription: string;
    defaultExpanded: boolean;
    bugs: Bug[];
    alertBugs: { [alertKey: string]: BugId[] };
}
export const AlertGroup = ({ tree, alerts, groupName, groupDescription, defaultExpanded, bugs, alertBugs }: AlertGroupProps) => {
    return <Accordion defaultExpanded={defaultExpanded}>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
            <Typography>
                <ShadowTooltip title={`There are ${alerts ? alerts.length : 0} ${groupName} not linked to any bugs`} >
                    <Chip
                        sx={{ marginRight: '8px' }}
                        label={alerts ? alerts.length : 0}
                        variant="outlined"
                        color={alerts && alerts.length > 0 ? 'primary' : undefined} />
                </ShadowTooltip>
                {' '}{groupName} <small style={{ opacity: '50%' }}>{groupDescription}</small>
            </Typography>
        </AccordionSummary>
        <AccordionDetails>
            {alerts.length > 1 ?
                <AlertTable alertBugs={alertBugs} alerts={alerts} tree={tree} bugs={bugs} /> :
                <Typography sx={{ opacity: '50%' }}>No alerts are currently in the {groupName} group.</Typography>
            }
        </AccordionDetails>
    </Accordion>;
}

const filterAlerts = (alerts: AlertJson[], filter: string): AlertJson[] => {
    if (filter === '') {
        return alerts;
    }
    const re = new RegExp(filter);
    return alerts.filter(alert => {
        if (alert.extension.builders.filter(b =>
            re.test(b.bucket) ||
            re.test(b.builder_group) ||
            re.test(b.name)).length > 0) {
            return true;
        }
        if (alert.extension.reason?.tests?.filter(t =>
            re.test(t.test_id) ||
            re.test(t.test_id)).length > 0) {
            return true;
        }
        return re.test(alert.title) || re.test(alert.extension.reason?.step);
    });
}

interface BugGroupProps {
    bug: Bug;
    alerts: AlertJson[];
    tree: TreeJson;
    bugs: Bug[];
    alertBugs: { [alertKey: string]: BugId[] };
}

const BugGroup = ({ bug, alerts, tree, bugs, alertBugs }: BugGroupProps) => {
    return <>
        <Accordion defaultExpanded={false}>
            <AccordionSummary expandIcon={<ExpandMoreIcon />}>
                <div style={{ display: 'flex', justifyContent: 'space-between', width: '100%' }}>
                    <Typography sx={{ flexShrink: '1' }}>
                        <ShadowTooltip title={`There are ${alerts ? alerts.length : 0} alerts linked to this bug`}>
                            <Chip
                                sx={{ marginRight: '8px' }}
                                label={alerts ? alerts.length : 0}
                                variant="outlined"
                                color={alerts && alerts.length > 0 ? 'primary' : undefined} />
                        </ShadowTooltip>
                        {/* TODO: copy button because can't highlight the text here. */}
                        {' '}<a href={bug.link} style={{ textDecoration: 'none' }}>crbug.com/{bug.number}</a>
                        {' '}{bug.summary}
                        {' '}{bug.labels.map(l => <small key={l} style={{ opacity: '50%' }}> {l} </small>)}
                    </Typography>
                    <Typography sx={{ flexShrink: '0' }}>
                        <Chip label={<small>{bug.status}</small>} variant="outlined" />
                        <Chip
                            sx={{ marginLeft: '8px' }}
                            label={`P${bug.priority}`}
                            variant={bug.priority == 0 ? 'filled' : 'outlined'}
                            color={bug.priority < 2 ? 'primary' : undefined}
                        />
                    </Typography>
                </div>
            </AccordionSummary>
            <AccordionDetails>
                {alerts && alerts.length ?
                    <AlertTable alertBugs={alertBugs} alerts={alerts} tree={tree} bugs={bugs} /> :
                    <>
                        <Typography sx={{ opacity: '50%' }}>No alerts are currently linked to this bug.</Typography>
                        <Typography sx={{ opacity: '50%' }}>
                            To link an alert, click the
                            <IconButton onClick={e => e.stopPropagation()}>
                                <BugReportIcon />
                            </IconButton>
                            icon on the right of the alert.
                        </Typography>
                    </>
                }
            </AccordionDetails>
        </Accordion>
    </>
}

interface AlertsProps {
    tree: TreeJson;
    alerts: AlertJson[] | undefined | null;
    annotations: { [key: string]: AnnotationJson } | undefined | null;
    bugQueue: BugQueueJson;
}

const Alerts = ({ tree, alerts, annotations, bugQueue }: AlertsProps) => {
    if (!tree || !alerts) {
        return <></>;
    }

    const [filter, setFilter] = useState('');
    const consistentFailures: AlertJson[] = []
    const newFailures: AlertJson[] = []
    const filtered = filterAlerts(alerts, filter);

    const bugs = bugQueue.issues.map(i => bugFromJson(i, bugQueue.extras.priority_field)).sort((a, b) => a.priority - b.priority);
    const bugAlertMap: { [bug: string]: AlertJson[] } = {};
    const alertBugs: { [alertKey: string]: BugId[] } = {};
    if (annotations) {
        for (const alert of filtered) {
            const annotation = annotations[alert.key];
            for (const b of annotation?.bugs || []) {
                bugAlertMap[b.id] = bugAlertMap[b.id] || [];
                bugAlertMap[b.id].push(alert);
                alertBugs[alert.key] = alertBugs[alert.key] || [];
                alertBugs[alert.key].push(b);
            }
        }
    }
    for (const alert of filtered) {
        if (alertBugs[alert.key]) {
            continue;
        }
        const builder = alert.extension?.builders?.[0];
        const failureCount = builder && builder.first_failure_build_number == 0 ? undefined : builder.latest_failure_build_number - builder.first_failure_build_number + 1;
        const isNewFailure = failureCount === 1;
        if (isNewFailure) {
            newFailures.push(alert);
        } else {
            consistentFailures.push(alert);
        }
    }
    return <>
        <TextField
            id="input-with-icon-textfield"
            placeholder="Filter Alerts and Bugs"
            InputProps={{
                startAdornment: (
                    <InputAdornment position="start">
                        <SearchIcon />
                    </InputAdornment>
                ),
            }}
            variant="outlined"
            fullWidth
            value={filter}
            onChange={e => setFilter(e.target.value)}
        />
        <AlertGroup groupName={'Consistent Failures'} alertBugs={alertBugs} alerts={consistentFailures} tree={tree} groupDescription="Failures that have occurred at least 2 times in a row and are not linked with a bug" defaultExpanded={true} bugs={bugs} />
        <AlertGroup groupName={'New Failures'} alertBugs={alertBugs} alerts={newFailures} tree={tree} groupDescription="Failures that have only been seen once and are not linked with a bug" defaultExpanded={false} bugs={bugs} />

        <Typography variant='h6' sx={{ margin: '24px 0 8px' }}>Bugs</Typography>
        {bugs.map(bug => {
            const numAlerts = bugAlertMap[bug.number]?.length || 0;
            if (filter != '' && numAlerts == 0) {
                return null;
            }
            return <BugGroup key={bug.link} bug={bug} alertBugs={alertBugs} alerts={bugAlertMap[bug.number]} tree={tree} bugs={bugs} />;
        })}
        {filter != '' && Object.keys(bugAlertMap).length == 0 && <Typography>No alerts associated with bugs match your search filter, try changing or removing the search filter.</Typography>}
    </>
}
interface Bug {
    number: string;
    link: string;
    summary: string;
    priority: number;
    status: string;
    labels: string[];
}

const bugFromJson = (bug: BugJson, priorityField: string) => {
    // TODO: Make this work for other projects and buganizer.
    const queueLabel = 'Sheriff-Chromium';
    const number = /[0-9]+/.exec(bug.name)?.[0] || '';
    return {
        number: number,
        link: `https://crbug.com/${number}`,
        summary: bug.summary,
        priority: parseInt(bug.field_values.filter(f => f.field == priorityField)?.[0]?.value),
        status: bug.status.status,
        labels: bug.labels.map(l => l.label).filter(l => l != queueLabel),
    };
}

const mockBugs: BugQueueJson = {
    "issues": [
        {
            "name": "projects/chromium/issues/1508286",
            "summary": "Step \"browser_tests on Ubuntu-22.04\" failing on builder \"chromium/ci/Linux Tests (dbg)(1)\"",
            "state": 1,
            "status": {
                "status": "Started",
                "derivation": 1
            },
            "reporter": "users/3968022560",
            "owner": {
                "user": "users/3968022560",
                "derivation": 1
            },
            "labels": [
                {
                    "label": "Restrict-View-Google",
                    "derivation": 1
                },
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                },
                {
                    "label": "Filed-Via-SoM",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/36250230",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/12",
                    "value": "Linux",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "1",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Task",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701773129
            },
            "modify_time": {
                "seconds": 1701773752
            },
            "component_modify_time": {
                "seconds": 1701773129
            },
            "status_modify_time": {
                "seconds": 1701773129
            },
            "owner_modify_time": {
                "seconds": 1701773129
            },
            "star_count": 1
        },
        {
            "name": "projects/chromium/issues/1508177",
            "summary": "Builder \"Linux Tests (dbg)(1)\" is timing out",
            "state": 1,
            "status": {
                "status": "Untriaged",
                "derivation": 1
            },
            "reporter": "users/3701420712",
            "labels": [
                {
                    "label": "Restrict-View-Google",
                    "derivation": 1
                },
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                },
                {
                    "label": "Filed-Via-SoM",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/36250211",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "1",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701735960
            },
            "modify_time": {
                "seconds": 1701736005
            },
            "component_modify_time": {
                "seconds": 1701735960
            },
            "status_modify_time": {
                "seconds": 1701735960
            },
            "owner_modify_time": {
                "seconds": 1701735960
            },
            "star_count": 1
        },
        {
            "name": "projects/chromium/issues/1507773",
            "summary": "Step \"webdriver_wpt_tests on Ubuntu-22.04\" failing on builder \"chromium/ci/Linux Tests (dbg)(1)\"",
            "state": 1,
            "status": {
                "status": "Assigned",
                "derivation": 1
            },
            "reporter": "users/3766047810",
            "owner": {
                "user": "users/3681878808",
                "derivation": 1
            },
            "cc_users": [
                {
                    "user": "users/665198580",
                    "derivation": 1
                },
                {
                    "user": "users/2937993386",
                    "derivation": 1
                }
            ],
            "labels": [
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                },
                {
                    "label": "Filed-Via-SoM",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "1",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug-Regression",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701686355
            },
            "modify_time": {
                "seconds": 1701704049
            },
            "component_modify_time": {
                "seconds": 1701686355
            },
            "status_modify_time": {
                "seconds": 1701686638
            },
            "owner_modify_time": {
                "seconds": 1701686629
            },
            "star_count": 1
        },
        {
            "name": "projects/chromium/issues/1506986",
            "summary": "Step \"ash_unittests on Ubuntu-20.04\" failing on builder \"chromium/ci/Linux ChromiumOS MSan Tests\"",
            "state": 1,
            "status": {
                "status": "Assigned",
                "derivation": 1
            },
            "reporter": "users/660343197",
            "owner": {
                "user": "users/1240625602",
                "derivation": 1
            },
            "labels": [
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                },
                {
                    "label": "Filed-Via-SoM",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/16274100",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "2",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/12",
                    "value": "Chrome",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701440937
            },
            "modify_time": {
                "seconds": 1701440937
            },
            "component_modify_time": {
                "seconds": 1701440937
            },
            "status_modify_time": {
                "seconds": 1701440937
            },
            "owner_modify_time": {
                "seconds": 1701440937
            },
            "star_count": 1
        },
        {
            "name": "projects/chromium/issues/1506562",
            "summary": "increase number of shards for browser_tests on Linux debug",
            "state": 1,
            "status": {
                "status": "Assigned",
                "derivation": 1
            },
            "reporter": "users/3523229613",
            "owner": {
                "user": "users/1419365815",
                "derivation": 1
            },
            "cc_users": [
                {
                    "user": "users/3916530482",
                    "derivation": 2
                }
            ],
            "labels": [
                {
                    "label": "Infra-Troopers",
                    "derivation": 1
                },
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/36250230",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/12",
                    "value": "Linux",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "1",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701356215
            },
            "modify_time": {
                "seconds": 1701712753
            },
            "component_modify_time": {
                "seconds": 1701712753
            },
            "status_modify_time": {
                "seconds": 1701709255
            },
            "owner_modify_time": {
                "seconds": 1701712753
            },
            "star_count": 3
        },
        {
            "name": "projects/chromium/issues/1505918",
            "summary": "Video-related \"content_browsertests\" tests failing on builder \"chromium/ci/Linux ChromiumOS MSan Tests\"",
            "state": 1,
            "status": {
                "status": "Assigned",
                "derivation": 1
            },
            "reporter": "users/1063553697",
            "owner": {
                "user": "users/546831754",
                "derivation": 1
            },
            "cc_users": [
                {
                    "user": "users/604747560",
                    "derivation": 1
                },
                {
                    "user": "users/546831754",
                    "derivation": 2
                },
                {
                    "user": "users/1370081956",
                    "derivation": 2
                },
                {
                    "user": "users/2554659444",
                    "derivation": 2
                },
                {
                    "user": "users/4013344190",
                    "derivation": 2
                }
            ],
            "labels": [
                {
                    "label": "Restrict-View-Google",
                    "derivation": 1
                },
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                },
                {
                    "label": "Filed-Via-SoM",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/36251819",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "2",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/12",
                    "value": "Chrome",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701222482
            },
            "modify_time": {
                "seconds": 1701307371
            },
            "component_modify_time": {
                "seconds": 1701222482
            },
            "status_modify_time": {
                "seconds": 1701295420
            },
            "owner_modify_time": {
                "seconds": 1701307371
            },
            "attachment_count": 1,
            "star_count": 1
        },
        {
            "name": "projects/chromium/issues/1505546",
            "summary": "Win11 test builder failing consistently",
            "state": 1,
            "status": {
                "status": "Assigned",
                "derivation": 1
            },
            "reporter": "users/950508013",
            "owner": {
                "user": "users/2546221183",
                "derivation": 1
            },
            "cc_users": [
                {
                    "user": "users/2267684703",
                    "derivation": 1
                },
                {
                    "user": "users/2402666702",
                    "derivation": 1
                }
            ],
            "labels": [
                {
                    "label": "Restrict-View-Google",
                    "derivation": 1
                },
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/36250863",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/12",
                    "value": "Windows",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "1",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701113201
            },
            "modify_time": {
                "seconds": 1701373311
            },
            "component_modify_time": {
                "seconds": 1701154847
            },
            "status_modify_time": {
                "seconds": 1701113544
            },
            "owner_modify_time": {
                "seconds": 1701373311
            },
            "star_count": 2
        },
        {
            "name": "projects/chromium/issues/1505509",
            "summary": "Step \"browser_tests on Ubuntu-22.04\" failing on builder \"chromium/ci/Linux Tests (dbg)(1)\"",
            "state": 1,
            "status": {
                "status": "Assigned",
                "derivation": 1
            },
            "reporter": "users/4003703220",
            "owner": {
                "user": "users/139842774",
                "derivation": 1
            },
            "cc_users": [
                {
                    "user": "users/139842774",
                    "derivation": 1
                },
                {
                    "user": "users/2327774568",
                    "derivation": 1
                },
                {
                    "user": "users/2715152911",
                    "derivation": 1
                },
                {
                    "user": "users/3104425463",
                    "derivation": 1
                }
            ],
            "labels": [
                {
                    "label": "Test-Flaky",
                    "derivation": 1
                },
                {
                    "label": "Sheriff-Chromium",
                    "derivation": 1
                },
                {
                    "label": "Filed-Via-SoM",
                    "derivation": 1
                },
                {
                    "label": "Top-Flakes",
                    "derivation": 1
                },
                {
                    "label": "build_failure_trigger_test_flake",
                    "derivation": 1
                }
            ],
            "components": [
                {
                    "component": "projects/chromium/componentDefs/36250615",
                    "derivation": 1
                }
            ],
            "field_values": [
                {
                    "field": "projects/chromium/fieldDefs/39",
                    "value": "1701734400",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/10",
                    "value": "Bug",
                    "derivation": 1
                },
                {
                    "field": "projects/chromium/fieldDefs/11",
                    "value": "2",
                    "derivation": 1
                }
            ],
            "create_time": {
                "seconds": 1701107822
            },
            "modify_time": {
                "seconds": 1701456847
            },
            "component_modify_time": {
                "seconds": 1701109991
            },
            "status_modify_time": {
                "seconds": 1701109991
            },
            "owner_modify_time": {
                "seconds": 1701115799
            },
            "star_count": 3
        }
    ],
    "extras": {
        "priority_field": "projects/chromium/fieldDefs/11"
    }
};

export class SomAlerts extends HTMLElement {
    cache: EmotionCache;
    modalCache: EmotionCache;
    child: HTMLSpanElement;
    props: AlertsProps = {
        tree: null as unknown as TreeJson, // We do not render until this has been set non-null.
        alerts: null,
        annotations: null,
        bugQueue: mockBugs,
    };

    constructor() {
        super();
        const root = this.attachShadow({ mode: 'open' });
        const parent = document.createElement('span');
        this.child = document.createElement('span');
        root.appendChild(parent).appendChild(this.child);
        this.cache = createCache({
            key: 'som',
            container: parent,
        });
    }
    connectedCallback() {
        this.render();
    }

    set tree(value: TreeJson) {
        console.log('tree: ', value);
        this.props.tree = value;
        this.render();
    }

    set alerts(value: AlertJson[] | null | undefined) {
        this.props.alerts = value;
        this.render();
    }

    set annotations(value: { [key: string]: AnnotationJson } | null | undefined) {
        this.props.annotations = value;
        this.render();
    }

    render() {
        if (!this.isConnected || !this.props.tree) {
            return;
        }
        render(
            <CacheProvider value={this.cache}>
                <QueryClientProvider client={queryClient}>
                    <EmotionCacheContext.Provider value={this.cache}>
                        <Alerts {...this.props} />
                    </EmotionCacheContext.Provider>
                </QueryClientProvider>
            </CacheProvider>,
            this.child
        );
    }
}

customElements.define('som-alerts', SomAlerts);