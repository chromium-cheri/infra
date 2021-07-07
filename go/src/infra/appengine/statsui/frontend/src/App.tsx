import React from 'react';
import { makeStyles } from '@material-ui/core/styles';
import { BrowserRouter as Router, Route, Switch } from 'react-router-dom';

import NavBar from './components/NavBar';
import NavPanel from './components/NavPanel';
import MetricsPage from './pages/MetricsPage';

const useStyles = makeStyles((theme) => ({
  content: {
    paddingTop: theme.spacing(4),
    paddingBottom: theme.spacing(4),
  },
}));

const App: React.FC = () => {
  const classes = useStyles();
  const [open, setOpen] = React.useState(false);

  const toggleDrawer = () => {
    setOpen(!open);
  };

  return (
    <Router>
      <NavBar toggleNavPanel={toggleDrawer} />
      <NavPanel open={open} />
      <main className={classes.content}>
        <Switch>
          <Route exact path="/" component={MetricsPage} />
          <Route path="/:dataSource" component={MetricsPage} />
        </Switch>
      </main>
    </Router>
  );
};

export default App;
