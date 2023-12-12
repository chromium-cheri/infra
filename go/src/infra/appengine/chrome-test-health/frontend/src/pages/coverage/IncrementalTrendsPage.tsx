import { Box } from '@mui/material';
import { TrendsContextProvider } from '../../features/coverage/trends/TrendsContext';
import TrendsToolbar from '../..//features/coverage/trends/TrendsToolbar';
import TrendsChart from '../../features/coverage/trends/TrendsChart';
import TrendsSearchParams from '../../features/coverage/trends/TrendsSearchParams';

function IncrementalTrendsPage() {
  const params = new URLSearchParams(window.location.search);
  const props = {
    platform: params.get('plat') || '',
    unitTestsOnly: params.get('isTest') === 'true',
    paths: params.getAll('paths') || [] as string[],
    presets: params.getAll('presets') || [] as string[],
    isAbsTrend: false,
  };

  return (
    <TrendsContextProvider {...props }>
      <TrendsToolbar />
      <Box sx={{ margin: '10px 20px' }}>
        <TrendsChart />
      </Box>
      <TrendsSearchParams />
    </TrendsContextProvider>
  );
}

export default IncrementalTrendsPage;
