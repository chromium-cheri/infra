
function initializeDialogBox() {
  var transferDialog = document.getElementById('transfer-ownership-dialog');
  $('transfer-ownership').addEventListener("click", function () {
    transferDialog.showModal();
  });

  var cancelButton = document.getElementById('cancel');

  cancelButton.addEventListener('click', function() {
    transferDialog.close();
  });

}
