'strict mode';

(function () {


class Chromemon {

  async intro() {
    await this.flashScreen()
    this.replaceUIWithBattleArena()
  }

  async flashScreen() {
    document.body.style.transition = 'filter 500ms linear';
    [5, 0, 5, 0].forEach((amount, index) => {
      setTimeout(() => {
        document.body.style.filter = `invert(${amount}%)`;
      }, index * 500);
    })

    return new Promise(resolve => setTimeout(resolve, 4 * 500))
  }

  replaceUIWithBattleArena() {
    document.querySelector('#cursorarea.vt.issuedescription').style.display = 'none';
    document.querySelector('#makechangesarea').style.display = 'none';
    document.querySelector('#makechanges .h4 label').innerText = 'What will you do?';

    /*
    var hp = document.createElement('div')
    hp.style.padding = '1em';
    hp.style.backgroundColor = '#222';
    hp.innerText = 'HP';

    // document.querySelector('td.issueheader').appendChild(hp)
    // better idea: use issueheader background color
    */
    document.querySelector('.issueheader').style.backgroundColor = 'green'
  }
}

var _crmn = new Chromemon()
_crmn.intro()

})()
