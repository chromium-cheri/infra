(function(window) {
  'use strict';
  const AlertTypes = {
    // StaleMaster indicates that we have no recent updates from the master.
    StaleMaster: 'stale-master',

    // HungBuilder indicates that a builder has been executing a step for too long.
    HungBuilder: 'hung-builder',

    // OfflineBuilder indicates that we have no recent updates from the builder.
    OfflineBuilder: 'offline-builder',

    // IdleBuilder indicates that a builder has not executed any builds recently
    // even though it has requests queued up.
    IdleBuilder: 'idle-builder',

    // InfraFailure indicates that a builder step failed due to infrastructure
    // problems rather than errors in the code it tried to build or execute.
    InfraFailure: 'infra-failure',

    // BuildFailure indicates that one of the build steps failed, must likely
    // due to the patch it's building/running with.
    BuildFailure: 'build-failure',
  };

  // These alert types are to be handled by Troopers rather than Sheriffs.
  const trooperAlertTypes = [
    AlertTypes.StaleMaster,
    AlertTypes.OfflineBuilder,
    AlertTypes.HungBuilder,
    AlertTypes.IdleBuilder,
  ];

  function isTrooperAlertType(alertType) {
    return trooperAlertTypes.indexOf(alertType) != -1;
  }

  window.isTrooperAlertType = isTrooperAlertType;
  window.AlertTypes = AlertTypes;
})(window);
