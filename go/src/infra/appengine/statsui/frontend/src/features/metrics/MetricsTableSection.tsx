import * as React from 'react';
import { useSelector } from 'react-redux';
import TableCell from '@material-ui/core/TableCell';
import TableRow from '@material-ui/core/TableRow';
import classnames from 'classnames';

import { format } from '../../utils/formatUtils';
import { selectCurrentSource } from '../dataSources/dataSourcesSlice';
import { Section } from './MetricsTable';

import styles from './MetricsTableSection.module.css';

interface Props {
  odd: boolean;
  rank?: number;
  indent?: boolean;
  dates: string[];
  section: Section;
}

const MetricsTableSection: React.FunctionComponent<Props> = ({
  odd,
  rank,
  indent,
  dates,
  section,
}: Props) => {
  const dataSource = useSelector(selectCurrentSource);

  return (
    <React.Fragment>
      {section.metrics.length == 0 && (
        <TableRow
          key="empty"
          className={classnames(styles.section, odd ? styles.odd : '')}
        >
          <TableCell className={styles.rank}>{rank}</TableCell>
          <TableCell className={styles.name}>
            {section.name === '' ? '-' : section.name}
          </TableCell>
          <TableCell></TableCell>
          {dates.map((date, i) => (
            <TableCell key={i} align="right" className={styles.data}>
              -
            </TableCell>
          ))}
        </TableRow>
      )}
      {section.metrics.map((metric, i) => (
        <TableRow
          key={metric.name}
          className={classnames(
            styles.section,
            odd ? styles.odd : '',
            indent ? styles.indent : ''
          )}
        >
          {i === 0 && (
            <TableCell className={styles.rank} rowSpan={section.metrics.length}>
              {rank}
            </TableCell>
          )}
          {i === 0 && (
            <TableCell
              className={classnames(styles.name)}
              rowSpan={section.metrics.length}
            >
              {section.name === '' ? '-' : section.name}
            </TableCell>
          )}
          <TableCell>{metric.name}</TableCell>
          {dates.map((date, i) => (
            <TableCell key={i} align="right" className={styles.data}>
              {date in metric.data
                ? format(
                    metric.data[date],
                    dataSource.metricMap[metric.name].unit
                  )
                : '-'}
            </TableCell>
          ))}
        </TableRow>
      ))}
      {section.subSections.map((subSection) => (
        <MetricsTableSection
          key={subSection.name}
          odd={odd}
          indent={true}
          dates={dates}
          section={subSection}
        />
      ))}
    </React.Fragment>
  );
};

export default MetricsTableSection;
